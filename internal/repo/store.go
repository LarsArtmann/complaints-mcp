// Package repo stores complaints as one JSON file per complaint. Every write
// is atomic and visible with its final permissions, and updates run under an
// exclusive lock so that several server processes can share one directory.
package repo

import (
	"context"
	"encoding/json/v2"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/gofrs/flock"
	atomicwrite "github.com/larsartmann/go-atomic-write"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

const (
	complaintFilePerm = 0o600
	storeDirPerm      = 0o750
	jsonSuffix        = ".json"
	lockFileName      = ".lock"
	lockRetryDelay    = 20 * time.Millisecond
)

// ErrNotFound reports that no stored complaint has the requested identifier.
var ErrNotFound = errors.New("complaint not found")

// missing reports that no stored complaint has the given identifier.
func missing(id domain.ComplaintID) error {
	return errors.Wrapf(ErrNotFound, "complaint %s", id)
}

// Tx reads and writes complaints inside one Update call. Reads see the state
// at the start of the update; writes are buffered until the update succeeds.
type Tx interface {
	List() ([]domain.Complaint, error)
	Get(id domain.ComplaintID) (domain.Complaint, error)
	Put(complaint domain.Complaint) error
}

// Store persists complaints.
type Store interface {
	// List returns every readable complaint in file name order. Unreadable
	// files are skipped and reported through the logger.
	List(ctx context.Context) ([]domain.Complaint, error)
	Get(ctx context.Context, id domain.ComplaintID) (domain.Complaint, error)
	// Update runs fn while holding the exclusive lock of the store. The
	// writes of fn are committed only when fn returns nil.
	Update(ctx context.Context, fn func(tx Tx) error) error
}

// FileStore is a Store backed by a directory of JSON files.
type FileStore struct {
	dir    string
	logger *slog.Logger
}

// Open creates dir when needed and returns the store that owns it.
func Open(dir string, logger *slog.Logger) (*FileStore, error) {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	if err := os.MkdirAll(dir, storeDirPerm); err != nil {
		return nil, errors.Wrapf(err, "create complaint directory %q", dir)
	}

	return &FileStore{dir: dir, logger: logger}, nil
}

// Dir returns the directory that backs the store.
func (s *FileStore) Dir() string {
	return s.dir
}

// List returns every readable complaint in file name order.
func (s *FileStore) List(ctx context.Context) ([]domain.Complaint, error) {
	if err := ctx.Err(); err != nil {
		return nil, errors.Wrap(err, "list complaints")
	}

	return s.readAll()
}

// Get returns the complaint with the given identifier.
func (s *FileStore) Get(ctx context.Context, id domain.ComplaintID) (domain.Complaint, error) {
	if err := ctx.Err(); err != nil {
		return domain.Complaint{}, errors.Wrap(err, "get complaint")
	}

	return s.read(id)
}

// Update runs fn while holding the exclusive lock of the store.
func (s *FileStore) Update(ctx context.Context, fn func(tx Tx) error) error {
	if err := ctx.Err(); err != nil {
		return errors.Wrap(err, "update complaints")
	}

	lock := flock.New(s.lockPath(), flock.SetPermissions(complaintFilePerm))

	locked, err := lock.TryLockContext(ctx, lockRetryDelay)
	if err != nil {
		return errors.Wrap(err, "lock the complaint store")
	}

	if !locked {
		return errors.New("could not lock the complaint store")
	}

	defer func() {
		if unlockErr := lock.Close(); unlockErr != nil {
			s.logger.Warn("releasing the complaint store lock failed", "error", unlockErr)
		}
	}()

	loaded, err := s.readAll()
	if err != nil {
		return err
	}

	tx := newFileTx(s, loaded)
	if err := fn(tx); err != nil {
		return err
	}

	return tx.commit()
}

func (s *FileStore) commit(complaint domain.Complaint) error {
	data, err := json.Marshal(complaint)
	if err != nil {
		return errors.Wrapf(err, "encode complaint %s", complaint.ID)
	}

	path := s.path(complaint.ID)
	if err := atomicwrite.WriteWithPerm(path, append(data, '\n'), complaintFilePerm); err != nil {
		return errors.Wrapf(err, "write complaint file %q", path)
	}

	return nil
}

func (s *FileStore) readAll() ([]domain.Complaint, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, errors.Wrapf(err, "read complaint directory %q", s.dir)
	}

	complaints := make([]domain.Complaint, 0, len(entries))
	for _, entry := range entries {
		if !isComplaintFile(entry) {
			continue
		}

		path := filepath.Join(s.dir, entry.Name())

		complaint, err := s.readFile(path)
		if err != nil {
			s.logger.Warn("skipping unreadable complaint file", "path", path, "error", err)

			continue
		}

		complaints = append(complaints, complaint)
	}

	return complaints, nil
}

func (s *FileStore) read(id domain.ComplaintID) (domain.Complaint, error) {
	if _, err := domain.ParseComplaintID(id.Get()); err != nil {
		return domain.Complaint{}, errors.Wrap(err, "read the stored complaint")
	}

	path := s.path(id)

	complaint, err := s.readFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.Complaint{}, missing(id)
		}

		return domain.Complaint{}, err
	}

	return complaint, nil
}

func (s *FileStore) readFile(path string) (domain.Complaint, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Complaint{}, errors.Wrapf(err, "open %q", path)
	}

	var complaint domain.Complaint
	if err := json.Unmarshal(data, &complaint); err != nil {
		return domain.Complaint{}, errors.Wrapf(err, "decode %q", path)
	}

	if err := complaint.Validate(); err != nil {
		return domain.Complaint{}, errors.Wrapf(err, "validate %q", path)
	}

	if s.path(complaint.ID) != path {
		return domain.Complaint{}, errors.Newf(
			"file name %q does not match the complaint id %s",
			filepath.Base(path),
			complaint.ID,
		)
	}

	return complaint, nil
}

func (s *FileStore) path(id domain.ComplaintID) string {
	return filepath.Join(s.dir, id.String()+jsonSuffix)
}

func (s *FileStore) lockPath() string {
	return filepath.Join(s.dir, lockFileName)
}

func isComplaintFile(entry os.DirEntry) bool {
	return !entry.IsDir() && strings.HasSuffix(entry.Name(), jsonSuffix)
}

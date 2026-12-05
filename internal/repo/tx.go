package repo

import (
	"github.com/cockroachdb/errors"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// fileTx is the transaction of one FileStore update.
type fileTx struct {
	store   *FileStore
	loaded  []domain.Complaint
	byID    map[string]domain.Complaint
	pending []domain.Complaint
}

func newFileTx(store *FileStore, loaded []domain.Complaint) *fileTx {
	byID := make(map[string]domain.Complaint, len(loaded))
	for _, complaint := range loaded {
		byID[complaint.ID.String()] = complaint
	}

	return &fileTx{store: store, loaded: loaded, byID: byID}
}

// List returns the complaints as they were when the update started.
func (tx *fileTx) List() ([]domain.Complaint, error) {
	return tx.loaded, nil
}

// Get returns the complaint with the given identifier as it was when the
// update started.
func (tx *fileTx) Get(id domain.ComplaintID) (domain.Complaint, error) {
	complaint, found := tx.byID[id.String()]
	if !found {
		return domain.Complaint{}, errors.Wrapf(ErrNotFound, "complaint %s", id)
	}

	return complaint, nil
}

// Put buffers complaint for writing when the update succeeds.
func (tx *fileTx) Put(complaint domain.Complaint) error {
	if err := complaint.Validate(); err != nil {
		return errors.Wrapf(err, "store complaint %s", complaint.ID)
	}

	tx.pending = append(tx.pending, complaint)

	return nil
}

func (tx *fileTx) commit() error {
	for _, complaint := range tx.pending {
		if err := tx.store.commit(complaint); err != nil {
			return err
		}
	}

	return nil
}

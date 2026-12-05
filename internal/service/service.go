// Package service holds the use cases of the complaint inbox: filing with
// duplicate folding, listing, reading and resolving complaints.
package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/cockroachdb/errors"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
)

const (
	// DefaultLimit is the number of complaints a listing returns when the
	// filter sets no limit.
	DefaultLimit = 20
	// MaxLimit is the largest number of complaints a listing returns.
	MaxLimit = 100
)

// Page is one page of a listing.
type Page struct {
	// Complaints are the returned matches, newest first.
	Complaints []domain.Complaint
	// Total counts the complaints that match the filter, before the limit.
	Total int
}

// Service is the complaint inbox.
type Service struct {
	store repo.Store
}

// New returns a service that stores complaints in store.
func New(store repo.Store) *Service {
	return &Service{store: store}
}

// File stores a new complaint, or folds the report into the open complaint of
// the same project that has the same normalized problem text. folded reports
// that an existing complaint was updated instead of a new one created.
func (s *Service) File(ctx context.Context, draft domain.Draft) (domain.Complaint, bool, error) {
	var (
		stored domain.Complaint
		folded bool
	)

	err := s.update(ctx, func(tx repo.Tx) error {
		existing, err := tx.List()
		if err != nil {
			return errors.Wrap(err, "list stored complaints")
		}

		match, found := findDuplicate(existing, draft)
		if found {
			match.RegisterOccurrence(time.Now())

			if err := tx.Put(match); err != nil {
				return errors.Wrap(err, "store the repeated complaint")
			}

			stored, folded = match, true

			return nil
		}

		complaint, err := domain.NewComplaint(draft, time.Now())
		if err != nil {
			return err
		}

		if err := tx.Put(complaint); err != nil {
			return errors.Wrap(err, "store the new complaint")
		}

		stored = complaint

		return nil
	})
	if err != nil {
		return domain.Complaint{}, false, err
	}

	return stored, folded, nil
}

func findDuplicate(complaints []domain.Complaint, draft domain.Draft) (domain.Complaint, bool) {
	for _, complaint := range complaints {
		if complaint.IsOpen() && complaint.Project == draft.Project &&
			complaint.MatchesProblem(draft.Problem) {
			return complaint, true
		}
	}

	return domain.Complaint{}, false
}

// List returns the complaints that match filter, newest first, at most
// filter.Limit of them. Total counts every match.
func (s *Service) List(ctx context.Context, filter Filter) (Page, error) {
	if err := s.ready(); err != nil {
		return Page{}, err
	}

	stored, err := s.store.List(ctx)
	if err != nil {
		return Page{}, errors.Wrap(err, "list stored complaints")
	}

	matches := make([]domain.Complaint, 0, len(stored))
	for _, complaint := range stored {
		if filter.Matches(complaint) {
			matches = append(matches, complaint)
		}
	}

	sortNewestFirst(matches)

	return Page{Complaints: matches[:min(filter.Limited(), len(matches))], Total: len(matches)}, nil
}

func sortNewestFirst(complaints []domain.Complaint) {
	slices.SortFunc(complaints, func(older, newer domain.Complaint) int {
		if order := newer.UpdatedAt.Compare(older.UpdatedAt); order != 0 {
			return order
		}

		return strings.Compare(newer.ID.String(), older.ID.String())
	})
}

// Get returns the complaint with the given identifier.
func (s *Service) Get(ctx context.Context, id domain.ComplaintID) (domain.Complaint, error) {
	if err := s.ready(); err != nil {
		return domain.Complaint{}, err
	}

	complaint, err := s.store.Get(ctx, id)
	if err != nil {
		return domain.Complaint{}, errors.Wrap(err, "read the stored complaint")
	}

	return complaint, nil
}

// Resolve applies a triage decision to an open complaint and returns the
// stored result.
func (s *Service) Resolve(
	ctx context.Context,
	id domain.ComplaintID,
	decision Decision,
) (domain.Complaint, error) {
	var stored domain.Complaint

	err := s.update(ctx, func(tx repo.Tx) error {
		complaint, err := tx.Get(id)
		if err != nil {
			return errors.Wrap(err, "read the stored complaint")
		}

		if err := complaint.Resolve(decision.Status, decision.Resolution, decision.By, time.Now()); err != nil {
			return err
		}

		if err := tx.Put(complaint); err != nil {
			return errors.Wrap(err, "store the resolved complaint")
		}

		stored = complaint

		return nil
	})
	if err != nil {
		return domain.Complaint{}, err
	}

	return stored, nil
}

func (s *Service) update(ctx context.Context, fn func(tx repo.Tx) error) error {
	if err := s.ready(); err != nil {
		return err
	}

	if err := s.store.Update(ctx, fn); err != nil {
		if isCallerError(err) {
			return err //nolint:wrapcheck // caller errors are passed through so callers can match them
		}

		return errors.Wrap(err, "update the complaint store")
	}

	return nil
}

var errNoStore = errors.New("the complaint service has no store")

func (s *Service) ready() error {
	if s == nil || s.store == nil {
		return errNoStore
	}

	return nil
}

func isCallerError(err error) bool {
	var (
		validation *domain.ValidationError
		notOpen    *domain.NotOpenError
	)

	return errors.As(err, &validation) ||
		errors.As(err, &notOpen) ||
		errors.Is(err, repo.ErrNotFound)
}

package service

import (
	"strings"

	"github.com/cockroachdb/errors"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// Decision is a triage decision on an open complaint.
type Decision struct {
	// Status is the closing state: StatusResolved or StatusRejected.
	Status domain.Status
	// Resolution is an optional note on what was done or why the complaint
	// is rejected.
	Resolution string
	// By names who decided.
	By string
}

// ParseDecision validates the raw values of a triage decision. by is the
// label of the decider.
func ParseDecision(status, resolution, by string) (Decision, error) {
	parsed, err := domain.ParseClosingStatus(status)
	if err != nil {
		return Decision{}, errors.Wrap(err, "read the status")
	}

	if _, err := domain.ParseAgent(by); err != nil {
		return Decision{}, &domain.ValidationError{
			Field: "resolvedBy",
			Value: by,
			Rule:  "must name who decided",
		}
	}

	return Decision{Status: parsed, Resolution: resolution, By: strings.TrimSpace(by)}, nil
}

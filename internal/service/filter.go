package service

import (
	"strings"

	"github.com/cockroachdb/errors"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// Filter narrows a listing. The zero value matches every complaint.
type Filter struct {
	// Project matches the project, ignoring case. The zero value matches
	// every project.
	Project domain.Project
	// Status matches the status. The zero value matches every status.
	Status domain.Status
	// Severity matches the severity. The zero value matches every severity.
	Severity domain.Severity
	// Query is a case-insensitive, whitespace-normalized substring of the
	// task, problem, detail, suggestion, source or resolution. Blank matches
	// every complaint.
	Query string
	// Limit caps the number of returned complaints. Zero or a negative value
	// means DefaultLimit; values above MaxLimit mean MaxLimit.
	Limit int
}

// NewFilter parses the raw filter values of a listing. Blank project, status
// and severity values mean "any"; a blank severity also means "any", unlike
// ParseSeverity.
func NewFilter(project, status, severity, query string, limit int) (Filter, error) {
	filter := Filter{Query: query, Limit: limit}

	var err error

	if strings.TrimSpace(project) != "" {
		if filter.Project, err = domain.ParseProject(project); err != nil {
			return Filter{}, errors.Wrap(err, "read the project label")
		}
	}

	if strings.TrimSpace(status) != "" {
		if filter.Status, err = domain.ParseStatus(status); err != nil {
			return Filter{}, errors.Wrap(err, "read the status")
		}
	}

	if strings.TrimSpace(severity) != "" {
		if filter.Severity, err = domain.ParseSeverity(severity); err != nil {
			return Filter{}, errors.Wrap(err, "read the severity")
		}
	}

	return filter, nil
}

// Matches reports whether the complaint passes every set condition of the
// filter.
func (f Filter) Matches(complaint domain.Complaint) bool {
	if !f.Project.IsZero() && !strings.EqualFold(f.Project.String(), complaint.Project.String()) {
		return false
	}

	if f.Status != "" && f.Status != complaint.Status {
		return false
	}

	if !f.Severity.IsZero() && f.Severity != complaint.Severity {
		return false
	}

	return f.MatchesQuery(complaint)
}

// MatchesQuery reports whether the query occurs in any text field of the
// complaint. A blank query matches.
func (f Filter) MatchesQuery(complaint domain.Complaint) bool {
	query := domain.NormalizeText(f.Query)
	if query == "" {
		return true
	}

	texts := [...]string{
		complaint.Task,
		complaint.Problem,
		complaint.Detail,
		complaint.Suggestion,
		complaint.Source,
		complaint.Resolution,
	}
	for _, text := range texts {
		if strings.Contains(domain.NormalizeText(text), query) {
			return true
		}
	}

	return false
}

// Limited returns the effective limit of the filter.
func (f Filter) Limited() int {
	switch {
	case f.Limit <= 0:
		return DefaultLimit
	case f.Limit > MaxLimit:
		return MaxLimit
	default:
		return f.Limit
	}
}

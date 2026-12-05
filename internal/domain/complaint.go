package domain

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cockroachdb/errors"
)

// Field length limits, shared by the storage model and the tool schemas.
const (
	MaxDetailLength     = 2000
	MaxProblemLength    = 2000
	MaxResolutionLength = 1000
	MaxSourceLength     = 200
	MaxSuggestionLength = 2000
	MaxTaskLength       = 500
)

// firstOccurrence is the occurrence count of a freshly filed complaint.
const firstOccurrence = 1

// maxShownValueLength bounds the value excerpt quoted in validation errors.
const maxShownValueLength = 60

// resolvedByField is the field name of the triage decider in errors.
const resolvedByField = "resolvedBy"

// Complaint is a structured report about missing, wrong or confusing
// information that an agent hit while working on a task.
type Complaint struct {
	ID          ComplaintID `json:"id"`
	Project     Project     `json:"project"`
	Agent       Agent       `json:"agent"`
	Task        string      `json:"task"`
	Problem     string      `json:"problem"`
	Detail      string      `json:"detail,omitzero"`
	Suggestion  string      `json:"suggestion,omitzero"`
	Source      string      `json:"source,omitzero"`
	Severity    Severity    `json:"severity"`
	Status      Status      `json:"status"`
	Occurrences int         `json:"occurrences"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
	ResolvedAt  *time.Time  `json:"resolvedAt,omitzero"`
	ResolvedBy  string      `json:"resolvedBy,omitzero"`
	Resolution  string      `json:"resolution,omitzero"`
}

// Draft carries the caller supplied fields of a new complaint.
type Draft struct {
	Agent      Agent
	Detail     string
	Problem    string
	Project    Project
	Severity   Severity
	Source     string
	Suggestion string
	Task       string
}

// NewComplaint validates a draft and returns a complaint in the open state,
// stamped with now. An unset severity falls back to DefaultSeverity.
func NewComplaint(draft Draft, now time.Time) (Complaint, error) {
	draft = normalizeDraft(draft)
	complaint := Complaint{
		Agent:       draft.Agent,
		Project:     draft.Project,
		Task:        draft.Task,
		Problem:     draft.Problem,
		Detail:      draft.Detail,
		Suggestion:  draft.Suggestion,
		Source:      draft.Source,
		Severity:    draft.Severity,
		Status:      StatusOpen,
		Occurrences: firstOccurrence,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	id, err := NewComplaintID()
	if err != nil {
		return Complaint{}, errors.Wrap(err, "create complaint")
	}

	complaint.ID = id
	if err := complaint.Validate(); err != nil {
		return Complaint{}, errors.Wrap(err, "create complaint")
	}

	return complaint, nil
}

// IsOpen reports whether the complaint still awaits a triage decision.
func (c *Complaint) IsOpen() bool {
	return c.Status.IsOpen()
}

// MatchesProblem reports whether the normalized problem text equals the
// normalized problem of the complaint. It is the key used to fold repeated
// reports into one complaint.
func (c *Complaint) MatchesProblem(problem string) bool {
	return NormalizeText(problem) == NormalizeText(c.Problem)
}

// Validate reports the first violated invariant of the complaint, if any.
func (c *Complaint) Validate() error {
	if _, err := ParseComplaintID(c.ID.String()); err != nil {
		return err
	}

	for _, rule := range c.fieldRules() {
		if err := rule.check(); err != nil {
			return err
		}
	}

	return c.validateEnums()
}

// RegisterOccurrence records that the same problem was reported again.
func (c *Complaint) RegisterOccurrence(at time.Time) {
	c.Occurrences++
	c.UpdatedAt = at
}

// Resolve applies a triage decision to an open complaint. The status must be
// StatusResolved or StatusRejected, and by records who decided.
func (c *Complaint) Resolve(status Status, note, by string, at time.Time) error {
	if !c.IsOpen() {
		return &NotOpenError{ID: c.ID, Status: c.Status}
	}

	if !status.IsClosing() {
		return &ValidationError{
			Field: statusField,
			Value: status.String(),
			Rule:  closingStatusRule(),
		}
	}

	if err := validateResolution(note, by); err != nil {
		return err
	}

	c.Status = status
	c.Resolution = strings.TrimSpace(note)
	c.ResolvedBy = strings.TrimSpace(by)
	c.ResolvedAt = &at
	c.UpdatedAt = at

	return nil
}

// fieldRule checks one text field of a complaint.
type fieldRule struct {
	max      int
	field    string
	value    string
	required bool
}

// check reports a ValidationError when the field violates the rule.
func (r fieldRule) check() error {
	trimmed := strings.TrimSpace(r.value)
	if r.required && trimmed == "" {
		return &ValidationError{Field: r.field, Value: trimmed, Rule: "must not be empty"}
	}

	if r.max > 0 && utf8.RuneCountInString(trimmed) > r.max {
		return &ValidationError{
			Field: r.field,
			Value: shorten(trimmed),
			Rule:  "must not exceed " + strconv.Itoa(r.max) + " characters",
		}
	}

	return nil
}

// fieldRules lists the text rules of the complaint fields.
func (c *Complaint) fieldRules() []fieldRule {
	return []fieldRule{
		{field: "project", value: c.Project.String(), max: MaxLabelLength, required: true},
		{field: "agent", value: c.Agent.String(), max: MaxLabelLength, required: true},
		{field: "task", value: c.Task, max: MaxTaskLength, required: true},
		{field: "problem", value: c.Problem, max: MaxProblemLength, required: true},
		{field: "detail", value: c.Detail, max: MaxDetailLength},
		{field: "suggestion", value: c.Suggestion, max: MaxSuggestionLength},
		{field: "source", value: c.Source, max: MaxSourceLength},
		{field: "resolution", value: c.Resolution, max: MaxResolutionLength},
	}
}

// normalizeDraft trims the text fields of a draft and applies defaults.
func normalizeDraft(draft Draft) Draft {
	if draft.Severity.IsZero() {
		draft.Severity = DefaultSeverity
	}

	draft.Task = strings.TrimSpace(draft.Task)
	draft.Problem = strings.TrimSpace(draft.Problem)
	draft.Detail = strings.TrimSpace(draft.Detail)
	draft.Suggestion = strings.TrimSpace(draft.Suggestion)
	draft.Source = strings.TrimSpace(draft.Source)

	return draft
}

// shorten abbreviates a value so that error messages stay readable.
func shorten(value string) string {
	runes := []rune(value)
	if len(runes) <= maxShownValueLength {
		return value
	}

	return string(runes[:maxShownValueLength]) + "..."
}

// validateEnums checks the enum and counter invariants of a complaint.
func (c *Complaint) validateEnums() error {
	if !c.Severity.IsValid() {
		return &ValidationError{
			Field: severityField,
			Value: c.Severity.String(),
			Rule:  severityRule(),
		}
	}

	if !c.Status.IsValid() {
		return &ValidationError{Field: statusField, Value: c.Status.String(), Rule: statusRule()}
	}

	if c.Occurrences < firstOccurrence {
		return &ValidationError{
			Field: "occurrences",
			Value: strconv.Itoa(c.Occurrences),
			Rule:  "must be at least " + strconv.Itoa(firstOccurrence),
		}
	}

	return nil
}

// validateResolution checks the note and the decider of a triage decision.
func validateResolution(note, by string) error {
	noteRule := fieldRule{field: "note", value: note, max: MaxResolutionLength}
	if err := noteRule.check(); err != nil {
		return err
	}

	_, err := parseLabel[AgentBrand](resolvedByField, by)

	return err
}

// NormalizeText folds text for duplicate detection: it is case folded and
// its whitespace is collapsed.
func NormalizeText(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

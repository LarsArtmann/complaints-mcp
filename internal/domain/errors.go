package domain

import "strconv"

// ValidationError reports a field value that violates a domain rule.
type ValidationError struct {
	Field string
	Value string
	Rule  string
}

// NotOpenError reports a triage action on a complaint that is no longer open.
type NotOpenError struct {
	ID     ComplaintID
	Status Status
}

// Error implements the error interface.
func (e *NotOpenError) Error() string {
	return "complaint " + e.ID.String() + " is already " + string(e.Status)
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return "invalid " + e.Field + " " + strconv.Quote(e.Value) + ": " + e.Rule
}

// Is reports whether target is any ValidationError, so errors.Is matches them.
func (e *ValidationError) Is(target error) bool {
	_, ok := target.(*ValidationError)

	return ok
}

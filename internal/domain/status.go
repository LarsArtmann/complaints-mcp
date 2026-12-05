package domain

import "strings"

// StatusOpen marks a complaint that still awaits a triage decision.
const StatusOpen = Status("open")

// StatusResolved marks a complaint whose cause was fixed.
const StatusResolved = Status("resolved")

// StatusRejected marks a complaint that will not be acted on.
const StatusRejected = Status("rejected")

// statusField is the field name of Status values in errors.
const statusField = "status"

// statusCount is the number of defined triage states.
const statusCount = 3

// Status is the triage state of a complaint.
type Status string

// statuses lists every triage state. It is the single source for validation,
// error messages and tool schemas.
func statuses() [statusCount]Status {
	return [statusCount]Status{StatusOpen, StatusResolved, StatusRejected}
}

// Statuses lists every triage state.
func Statuses() []Status {
	states := statuses()

	return states[:]
}

// ParseStatus normalizes and validates a status label.
func ParseStatus(raw string) (Status, error) {
	status := Status(strings.ToLower(strings.TrimSpace(raw)))
	if !status.IsValid() {
		return "", &ValidationError{Field: statusField, Value: raw, Rule: statusRule()}
	}

	return status, nil
}

// IsOpen reports whether the status still awaits a triage decision.
func (s Status) IsOpen() bool {
	return s == StatusOpen
}

// IsClosing reports whether the status is a triage decision that ends the
// open state of a complaint.
func (s Status) IsClosing() bool {
	return s == StatusResolved || s == StatusRejected
}

// ParseClosingStatus validates the status of a triage decision, which must
// name a closed state.
func ParseClosingStatus(raw string) (Status, error) {
	status, err := ParseStatus(raw)
	if err != nil {
		return "", err
	}

	if !status.IsClosing() {
		return "", &ValidationError{Field: statusField, Value: raw, Rule: closingStatusRule()}
	}

	return status, nil
}

// closingStatusRule describes the accepted statuses of a triage decision.
func closingStatusRule() string {
	return "must be " + StatusResolved.String() + " or " + StatusRejected.String()
}

// IsValid reports whether the status is one of the defined states.
func (s Status) IsValid() bool {
	states := statuses()
	for _, candidate := range states {
		if s == candidate {
			return true
		}
	}

	return false
}

// String returns the wire label of the status.
func (s Status) String() string {
	return string(s)
}

// statusRule describes the accepted status labels.
func statusRule() string {
	states := statuses()

	labels := make([]string, 0, len(states))
	for _, candidate := range states {
		labels = append(labels, candidate.String())
	}

	return "must be one of: " + strings.Join(labels, ", ")
}

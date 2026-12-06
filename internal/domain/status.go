package domain

import (
	"slices"
	"strings"
)

// StatusOpen marks a complaint that still awaits a triage decision.
const StatusOpen = Status("open")

// StatusResolved marks a complaint whose cause was fixed.
const StatusResolved = Status("resolved")

// StatusRejected marks a complaint that will not be acted on.
const StatusRejected = Status("rejected")

// statusField is the field name of Status values in errors.
const statusField = "status"

// closingStatusCount is the number of states a triage decision can close a
// complaint with.
const closingStatusCount = 2

// statusCount is the number of defined triage states: the open state and
// every closing state.
const statusCount = 1 + closingStatusCount

// Status is the triage state of a complaint.
type Status string

// closingStatuses lists every state a triage decision can close a complaint
// with. It is the single source for validation, error messages, shell
// completion and tool schemas.
func closingStatuses() [closingStatusCount]Status {
	return [closingStatusCount]Status{StatusResolved, StatusRejected}
}

// ClosingStatuses lists every state a triage decision can close a complaint
// with.
func ClosingStatuses() []Status {
	closing := closingStatuses()

	return closing[:]
}

// statuses lists every triage state, the open state first and then every
// closing state. It is the single source for validation, error messages and
// tool schemas.
func statuses() [statusCount]Status {
	closing := closingStatuses()
	states := [statusCount]Status{StatusOpen}

	copy(states[1:], closing[:])

	return states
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
	closing := closingStatuses()

	return slices.Contains(closing[:], s)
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
	closing := closingStatuses()

	return oneOfRule(closing[:])
}

// IsValid reports whether the status is one of the defined states.
func (s Status) IsValid() bool {
	states := statuses()

	return slices.Contains(states[:], s)
}

// String returns the wire label of the status.
func (s Status) String() string {
	return string(s)
}

// statusRule describes the accepted status labels.
func statusRule() string {
	states := statuses()

	return oneOfRule(states[:])
}

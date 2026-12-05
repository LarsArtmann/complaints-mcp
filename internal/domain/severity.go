package domain

import "strings"

// SeverityLow marks a minor inconvenience with an obvious workaround.
const SeverityLow = Severity("low")

// SeverityMedium marks a notable detour or repeated guesswork.
const SeverityMedium = Severity("medium")

// SeverityHigh marks a blocked task without a workable path forward.
const SeverityHigh = Severity("high")

// SeverityCritical marks a complete stall caused by the missing information.
const SeverityCritical = Severity("critical")

// DefaultSeverity grades complaints whose author did not pick a level.
const DefaultSeverity = SeverityMedium

// severityField is the field name of Severity values in errors.
const severityField = "severity"

// severityCount is the number of defined severity levels.
const severityCount = 4

// Severity grades how strongly a complaint blocked the reporting agent.
type Severity string

// severityLevels lists every level from least to most blocking. It is the
// single source for validation, error messages and tool schemas.
func severityLevels() [severityCount]Severity {
	return [severityCount]Severity{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
}

// Severities lists every level from least to most blocking.
func Severities() []Severity {
	levels := severityLevels()

	return levels[:]
}

// ParseSeverity normalizes and validates a severity label. Blank input yields
// DefaultSeverity.
func ParseSeverity(raw string) (Severity, error) {
	severity := Severity(strings.ToLower(strings.TrimSpace(raw)))
	if severity.IsZero() {
		return DefaultSeverity, nil
	}

	if !severity.IsValid() {
		return "", &ValidationError{Field: severityField, Value: raw, Rule: severityRule()}
	}

	return severity, nil
}

// IsZero reports whether the severity was left unset.
func (s Severity) IsZero() bool {
	return s == ""
}

// IsValid reports whether the severity is one of the defined levels.
func (s Severity) IsValid() bool {
	levels := severityLevels()
	for _, candidate := range levels {
		if s == candidate {
			return true
		}
	}

	return false
}

// String returns the wire label of the severity.
func (s Severity) String() string {
	return string(s)
}

// severityRule describes the accepted severity labels.
func severityRule() string {
	levels := severityLevels()

	labels := make([]string, 0, len(levels))
	for _, candidate := range levels {
		labels = append(labels, candidate.String())
	}

	return "must be one of: " + strings.Join(labels, ", ")
}

package domain

import (
	"strconv"
	"strings"
	"unicode/utf8"

	brandid "github.com/larsartmann/go-branded-id"
)

// UnknownLabel marks a project or agent that could not be determined.
const UnknownLabel = "unknown"

// DefaultAgent names the filer of complaints whose author did not identify
// itself.
const DefaultAgent = UnknownLabel

// MaxLabelLength bounds the length of project and agent labels.
const MaxLabelLength = 100

// labelRule describes the accepted project and agent labels.
func labelRule() string {
	return "must be a non-empty label of at most " + strconv.Itoa(MaxLabelLength) +
		" characters"
}

// AgentBrand brands agent labels. The brand has no name on purpose, so that
// the String method of Agent returns the bare label.
// brandid-lint:ignore(BD001) a named brand would prefix every stored agent label with "Agent:"
type AgentBrand struct{}

// ProjectBrand brands project labels. The brand has no name on purpose, so
// that the String method of Project returns the bare label.
// brandid-lint:ignore(BD001) a named brand would prefix every stored project label with "Project:"
type ProjectBrand struct{}

// Agent names the AI agent that filed a complaint, for example "crush".
type Agent = brandid.ID[AgentBrand, string]

// Project identifies the repository or workspace a complaint belongs to,
// for example "LarsArtmann/complaints-mcp".
type Project = brandid.ID[ProjectBrand, string]

// ParseAgent validates and brands an agent label.
func ParseAgent(raw string) (Agent, error) {
	return parseLabel[AgentBrand]("agent", raw)
}

// ParseProject validates and brands a project label.
func ParseProject(raw string) (Project, error) {
	return parseLabel[ProjectBrand]("project", raw)
}

// parseLabel trims raw and checks that it is a short, non empty label.
func parseLabel[Brand any](field, raw string) (brandid.ID[Brand, string], error) {
	label := strings.TrimSpace(raw)
	if label == "" || utf8.RuneCountInString(label) > MaxLabelLength {
		return brandid.NewID[Brand](""), &ValidationError{
			Field: field,
			Value: raw,
			Rule:  labelRule(),
		}
	}

	return brandid.NewID[Brand](label), nil
}

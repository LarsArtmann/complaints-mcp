package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

var invalidLabelInputs = []struct {
	name string
	raw  string
}{
	{name: "empty input is rejected", raw: ""},
	{name: "blank input is rejected with raw value", raw: "   "},
	{name: "101 ascii runes are rejected", raw: strings.Repeat("a", 101)},
	{name: "101 multibyte runes are rejected", raw: strings.Repeat("ä", 101)},
}

func assertLabelRejected[T any](t *testing.T, parse func(string) (T, error), raw, field string) {
	t.Helper()

	_, err := parse(raw)

	valErr, ok := errors.AsType[*domain.ValidationError](err)
	if !ok {
		t.Fatalf("parse(%q) error = %T, want *domain.ValidationError", raw, err)
	}

	if valErr.Field != field {
		t.Fatalf("Field = %q, want %q", valErr.Field, field)
	}

	if valErr.Value != raw {
		t.Fatalf("Value = %q, want raw input %q", valErr.Value, raw)
	}
}

func TestParseProject(t *testing.T) {
	t.Parallel()

	t.Run("trims surrounding whitespace", func(t *testing.T) {
		t.Parallel()

		project, err := domain.ParseProject(" LarsArtmann/complaints-mcp ")
		if err != nil {
			t.Fatalf("ParseProject() error = %v", err)
		}

		if project.String() != "LarsArtmann/complaints-mcp" {
			t.Fatalf("String() = %q, want %q", project.String(), "LarsArtmann/complaints-mcp")
		}
	})

	t.Run("rejects invalid labels", func(t *testing.T) {
		t.Parallel()

		for _, tc := range invalidLabelInputs {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				assertLabelRejected(t, domain.ParseProject, tc.raw, "project")
			})
		}
	})

	t.Run("accepts 100 ascii runes", func(t *testing.T) {
		t.Parallel()

		project, err := domain.ParseProject(strings.Repeat("a", 100))
		if err != nil {
			t.Fatalf("ParseProject() error = %v", err)
		}

		if project.String() != strings.Repeat("a", 100) {
			t.Fatalf("String() = %q, want the 100 rune label", project.String())
		}
	})

	t.Run("error message quotes the label rule", func(t *testing.T) {
		t.Parallel()

		_, err := domain.ParseProject("")

		valErr, ok := errors.AsType[*domain.ValidationError](err)
		if !ok {
			t.Fatalf("ParseProject() error = %T, want *domain.ValidationError", err)
		}

		want := `invalid project "": must be a non-empty label of at most 100 characters`
		if valErr.Error() != want {
			t.Fatalf("Error() = %q, want %q", valErr.Error(), want)
		}
	})
}

func TestParseAgent(t *testing.T) {
	t.Parallel()

	t.Run("trims surrounding whitespace", func(t *testing.T) {
		t.Parallel()

		agent, err := domain.ParseAgent(" crush ")
		if err != nil {
			t.Fatalf("ParseAgent() error = %v", err)
		}

		if agent.String() != "crush" {
			t.Fatalf("String() = %q, want %q", agent.String(), "crush")
		}
	})

	t.Run("rejects invalid labels", func(t *testing.T) {
		t.Parallel()

		for _, tc := range invalidLabelInputs {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				assertLabelRejected(t, domain.ParseAgent, tc.raw, "agent")
			})
		}
	})

	t.Run("accepts 100 ascii runes", func(t *testing.T) {
		t.Parallel()

		agent, err := domain.ParseAgent(strings.Repeat("a", 100))
		if err != nil {
			t.Fatalf("ParseAgent() error = %v", err)
		}

		if agent.String() != strings.Repeat("a", 100) {
			t.Fatalf("String() = %q, want the 100 rune label", agent.String())
		}
	})
}

func TestDefaultAgent(t *testing.T) {
	t.Parallel()

	if domain.DefaultAgent != "unknown" {
		t.Fatalf("DefaultAgent = %q, want %q", domain.DefaultAgent, "unknown")
	}
}

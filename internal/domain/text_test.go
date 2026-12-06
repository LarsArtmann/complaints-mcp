package domain_test

import (
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

func TestNormalizeText(t *testing.T) {
	t.Parallel()

	if got := domain.NormalizeText("  A   b\nC "); got != "a b c" {
		t.Fatalf("NormalizeText() = %q, want %q", got, "a b c")
	}
}

func TestFirstNonBlank(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    string
		fallback string
		want     string
	}{
		{name: "keeps the value", value: "given", fallback: "other", want: "given"},
		{
			name:     "keeps a value that surrounds text with whitespace",
			value:    " given ",
			fallback: "other",
			want:     " given ",
		},
		{name: "uses the fallback for an empty value", value: "", fallback: "other", want: "other"},
		{name: "uses the fallback for whitespace", value: "  ", fallback: "other", want: "other"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.FirstNonBlank(tt.value, tt.fallback); got != tt.want {
				t.Errorf("FirstNonBlank(%q, %q) = %q, want %q", tt.value, tt.fallback, got, tt.want)
			}
		})
	}
}

func TestShorten(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		text  string
		limit int
		want  string
	}{
		{name: "keeps text within the limit", text: "short", limit: 5, want: "short"},
		{name: "keeps empty text", text: "", limit: 3, want: ""},
		{name: "cuts long text and adds an ellipsis", text: "abcdefgh", limit: 3, want: "abc..."},
		{name: "counts runes, not bytes", text: "äöüß€", limit: 3, want: "äöü..."},
		{name: "drops whitespace at the cut", text: "ab cd", limit: 3, want: "ab..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.Shorten(tt.text, tt.limit); got != tt.want {
				t.Errorf("Shorten(%q, %d) = %q, want %q", tt.text, tt.limit, got, tt.want)
			}
		})
	}
}

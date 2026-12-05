package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

func TestWriteListingEmptyPage(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	page := service.Page{}

	if err := writeListing(&output, page); err != nil {
		t.Fatalf("writeListing() error = %v", err)
	}

	if got := output.String(); got != "No complaint matches.\n" {
		t.Errorf("writeListing() output = %q, want the empty notice", got)
	}
}

func TestWriteListingOneRow(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	complaint := fileStoredComplaint(t, newTestApp(t))
	page := service.Page{
		Complaints: []domain.Complaint{complaint},
		Total:      1,
	}

	if err := writeListing(&output, page); err != nil {
		t.Fatalf("writeListing() error = %v", err)
	}

	requireContains(t, output.String(),
		"1 of 1 complaints",
		complaint.ID.String(),
		testProblem,
	)
}

func TestWriteComplaintOpenSkipsEmptyFields(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	complaint := fileStoredComplaint(t, newTestApp(t))

	if err := writeComplaint(&output, complaint); err != nil {
		t.Fatalf("writeComplaint() error = %v", err)
	}

	form := output.String()
	if strings.Contains(form, "Detail") || strings.Contains(form, "Suggestion") {
		t.Errorf("writeComplaint() output %q shows empty fields", form)
	}

	requireContains(t, form, "Task", "Problem", "open")
}

func TestWriteComplaintResolvedShowsCloser(t *testing.T) {
	t.Parallel()

	cli := newTestApp(t)
	stored := fileStoredComplaint(t, cli)

	inbox, err := cli.inbox()
	if err != nil {
		t.Fatalf("inbox() error = %v", err)
	}

	decision, err := service.ParseDecision("resolved", "fixed it", "triager")
	if err != nil {
		t.Fatalf("ParseDecision() error = %v", err)
	}

	complaint, err := inbox.Resolve(context.Background(), stored.ID, decision)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	var output bytes.Buffer

	if err := writeComplaint(&output, complaint); err != nil {
		t.Fatalf("writeComplaint() error = %v", err)
	}

	requireContains(t, output.String(), "Closed", "triager", "Resolution", "fixed it")
}

func TestWriteFieldMultiline(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	if err := writeField(&output, "Task", "first\nsecond"); err != nil {
		t.Fatalf("writeField() error = %v", err)
	}

	lines := strings.Split(output.String(), "\n")
	if len(lines) != 3 || !strings.HasSuffix(lines[0], " first") {
		t.Fatalf("writeField() output = %q, want two aligned lines", output.String())
	}

	if !strings.Contains(lines[1], "second") {
		t.Errorf("second line = %q, want the continuation", lines[1])
	}
}

func TestWriteLine(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer

	if err := writeLine(&output, "hello"); err != nil {
		t.Fatalf("writeLine() error = %v", err)
	}

	if got := output.String(); got != "hello\n" {
		t.Errorf("writeLine() output = %q, want %q", got, "hello\n")
	}
}

func TestSingleLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "collapses whitespace", text: "  a\n\tb  ", want: "a b"},
		{name: "keeps plain text", text: "already flat", want: "already flat"},
		{name: "empties blank text", text: " \n ", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := singleLine(tt.text); got != tt.want {
				t.Errorf("singleLine(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestTimes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		count int
		want  string
	}{
		{count: 1, want: "1 time"},
		{count: 2, want: "2 times"},
		{count: 12, want: "12 times"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := times(tt.count); got != tt.want {
				t.Errorf("times(%d) = %q, want %q", tt.count, got, tt.want)
			}
		})
	}
}

func TestShortenKeepsShortText(t *testing.T) {
	t.Parallel()

	text := "short"
	if got := shorten(text, listProblemRuns); got != text {
		t.Errorf("shorten(%q) = %q, want %q", text, got, text)
	}
}

func TestShortenTruncatesLongText(t *testing.T) {
	t.Parallel()

	text := strings.Repeat("x", listProblemRuns+1)
	got := shorten(text, listProblemRuns)

	if len(got) != listProblemRuns+3 || !strings.HasSuffix(got, "...") {
		t.Errorf("shorten() = %d runes, want %d plus an ellipsis",
			len([]rune(got)), listProblemRuns)
	}
}

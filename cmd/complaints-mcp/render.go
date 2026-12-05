package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/cockroachdb/errors"
	"github.com/dustin/go-humanize/english"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

const (
	datetimeLayout   = "2006-01-02 15:04"
	listProblemRuns  = 80
	fieldLabelWidth  = 11
	tabwriterPadding = 2
)

func writeJSON(w io.Writer, value any) error {
	var buffer bytes.Buffer
	if err := json.MarshalWrite(&buffer, value, jsontext.WithIndent("\t")); err != nil {
		return errors.Wrap(err, "encode as JSON")
	}

	return writeLine(w, buffer.String())
}

func writeListing(w io.Writer, page service.Page) error {
	if len(page.Complaints) == 0 {
		return writeLine(w, "No complaint matches.")
	}

	summary := fmt.Sprintf("%d of %d complaints, newest first:", len(page.Complaints), page.Total)
	if err := writeLine(w, summary); err != nil {
		return err
	}

	table := tabwriter.NewWriter(w, 0, 0, tabwriterPadding, ' ', 0)

	header := "ID\tSTATUS\tSEVERITY\tCOUNT\tPROJECT\tAGENT\tUPDATED\tPROBLEM"
	if _, err := fmt.Fprintln(table, header); err != nil {
		return errors.Wrap(err, "write the complaint table")
	}

	for _, complaint := range page.Complaints {
		row := strings.Join([]string{
			complaint.ID.String(),
			complaint.Status.String(),
			complaint.Severity.String(),
			strconv.Itoa(complaint.Occurrences),
			complaint.Project.String(),
			complaint.Agent.String(),
			complaint.UpdatedAt.Format(datetimeLayout),
			shorten(singleLine(complaint.Problem), listProblemRuns),
		}, "\t")
		if _, err := fmt.Fprintln(table, row); err != nil {
			return errors.Wrap(err, "write the complaint table")
		}
	}

	return errors.Wrap(table.Flush(), "write the complaint table")
}

func writeComplaint(output io.Writer, complaint domain.Complaint) error {
	fields := []struct {
		label string
		value string
	}{
		{"Complaint", complaint.ID.String()},
		{"Status", complaint.Status.String() + " (" + complaint.Severity.String() + "), reported " +
			times(complaint.Occurrences)},
		{"Project", complaint.Project.String()},
		{"Agent", complaint.Agent.String()},
		{"Created", complaint.CreatedAt.Format(datetimeLayout)},
		{"Updated", complaint.UpdatedAt.Format(datetimeLayout)},
		{"Task", complaint.Task},
		{"Problem", complaint.Problem},
		{"Detail", complaint.Detail},
		{"Suggestion", complaint.Suggestion},
		{"Source", complaint.Source},
	}

	if complaint.ResolvedAt != nil {
		closed := complaint.Status.String() + " by " + complaint.ResolvedBy +
			" at " + complaint.ResolvedAt.Format(datetimeLayout)
		fields = append(fields, struct {
			label string
			value string
		}{"Closed", closed})
	}

	if complaint.Resolution != "" {
		fields = append(fields, struct {
			label string
			value string
		}{"Resolution", complaint.Resolution})
	}

	for _, field := range fields {
		if field.value == "" {
			continue
		}

		if err := writeField(output, field.label, field.value); err != nil {
			return err
		}
	}

	return nil
}

func writeField(w io.Writer, label, value string) error {
	padded := (label + ":") + strings.Repeat(" ", max(fieldLabelWidth-len(label), 1))
	indent := strings.Repeat(" ", len(padded))

	for index, line := range strings.Split(value, "\n") {
		prefix := padded
		if index > 0 {
			prefix = indent
		}

		if err := writeLine(w, prefix+" "+line); err != nil {
			return err
		}
	}

	return nil
}

func writeLine(w io.Writer, line string) error {
	_, err := fmt.Fprintln(w, line)

	return errors.Wrap(err, "write the output")
}

func singleLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func times(count int) string {
	return strconv.Itoa(count) + " " + english.PluralWord(count, "time", "")
}

func shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return strings.TrimSpace(string(runes[:limit])) + "..."
}

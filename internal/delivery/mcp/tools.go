package delivery

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

// Tool names.
const (
	toolFile    = "file_complaint"
	toolGet     = "get_complaint"
	toolList    = "list_complaints"
	toolResolve = "resolve_complaint"
)

const (
	idLength          = 36
	maxListedLimit    = service.MaxLimit
	minimumLimit      = 1
	maxSummaryProblem = 200
	maxSummaryTask    = 120
	summaryDateLayout = "2006-01-02"
	ellipsis          = "..."
)

func listComplaintsTool() (*mcpsdk.Tool, error) {
	schema, err := inputSchemaFor[ListComplaintsInput](func(properties map[string]*jsonschema.Schema) {
		properties["status"].Enum = labels(domain.Statuses())
		properties["severity"].Enum = labels(domain.Severities())
		properties["limit"].Minimum = number(minimumLimit)
		properties["limit"].Maximum = number(maxListedLimit)
		properties["limit"].Default = fmt.Appendf(nil, "%d", service.DefaultLimit)
	})

	return tool(toolList, "List complaints", listComplaintsDescription, readOnlyHints(), schema, err)
}

func getComplaintTool() (*mcpsdk.Tool, error) {
	schema, err := inputSchemaFor[GetComplaintInput](func(properties map[string]*jsonschema.Schema) {
		properties["id"].MaxLength = new(idLength)
	})

	return tool(toolGet, "Read a complaint", getComplaintDescription, readOnlyHints(), schema, err)
}

func fileComplaintTool() (*mcpsdk.Tool, error) {
	schema, err := inputSchemaFor[FileComplaintInput](func(properties map[string]*jsonschema.Schema) {
		properties["task"].MaxLength = new(domain.MaxTaskLength)
		properties["problem"].MaxLength = new(domain.MaxProblemLength)
		properties["detail"].MaxLength = new(domain.MaxDetailLength)
		properties["suggestion"].MaxLength = new(domain.MaxSuggestionLength)
		properties["source"].MaxLength = new(domain.MaxSourceLength)
		properties["severity"].Enum = labels(domain.Severities())
		properties["severity"].Default = fmt.Appendf(nil, "%q", domain.DefaultSeverity)
		properties["project"].MaxLength = new(domain.MaxLabelLength)
		properties["agent"].MaxLength = new(domain.MaxLabelLength)
	})

	return tool(toolFile, "File a complaint", fileComplaintDescription, addingHints(), schema, err)
}

func resolveComplaintTool() (*mcpsdk.Tool, error) {
	schema, err := inputSchemaFor[ResolveComplaintInput](func(properties map[string]*jsonschema.Schema) {
		properties["id"].MaxLength = new(idLength)
		properties["status"].Enum = labels([]domain.Status{domain.StatusResolved, domain.StatusRejected})
		properties["resolution"].MaxLength = new(domain.MaxResolutionLength)
		properties["by"].MaxLength = new(domain.MaxLabelLength)
	})

	return tool(toolResolve, "Resolve a complaint", resolveComplaintDescription, changingHints(), schema, err)
}

func tool(
	name, title, description string,
	hints mcpsdk.ToolAnnotations,
	schema *jsonschema.Schema,
	err error,
) (*mcpsdk.Tool, error) {
	if err != nil {
		return nil, err
	}

	return &mcpsdk.Tool{
		Name:        name,
		Title:       title,
		Description: description,
		Annotations: &hints,
		InputSchema: schema,
	}, nil
}

func inputSchemaFor[T any](tune func(properties map[string]*jsonschema.Schema)) (*jsonschema.Schema, error) {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		return nil, err
	}

	tune(schema.Properties)

	return schema, nil
}

func readOnlyHints() mcpsdk.ToolAnnotations {
	return mcpsdk.ToolAnnotations{
		ReadOnlyHint:    true,
		DestructiveHint: new(false),
		IdempotentHint:  true,
		OpenWorldHint:   new(false),
	}
}

func addingHints() mcpsdk.ToolAnnotations {
	return mcpsdk.ToolAnnotations{
		DestructiveHint: new(false),
		OpenWorldHint:   new(false),
	}
}

func changingHints() mcpsdk.ToolAnnotations {
	return mcpsdk.ToolAnnotations{
		DestructiveHint: new(true),
		OpenWorldHint:   new(false),
	}
}

func labels[T ~string](values []T) []any {
	result := make([]any, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}

	return result
}

func number(value int) *float64 {
	converted := float64(value)

	return &converted
}

func listingText(output ListComplaintsOutput) string {
	var lines []string
	if output.Returned == 0 {
		lines = append(lines, "No complaint matches. File one with "+toolFile+".")
	} else {
		lines = append(lines, fmt.Sprintf(
			"Showing %d of %d matching complaints, newest first. Read one in full with %s <id>.",
			output.Returned,
			output.Total,
			toolGet,
		))
	}

	for _, complaint := range output.Complaints {
		lines = append(lines, fmt.Sprintf(
			"%s  %s  %s  x%d  %s  %s  %s  %s",
			complaint.ID,
			complaint.Status,
			complaint.Severity,
			complaint.Occurrences,
			complaint.Project,
			complaint.Agent,
			complaint.UpdatedAt.Format(summaryDateLayout),
			shorten(complaint.Problem, maxSummaryProblem),
		))
	}

	return strings.Join(lines, "\n")
}

func shorten(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}

	runes := []rune(text)

	return strings.TrimSpace(string(runes[:limit])) + ellipsis
}

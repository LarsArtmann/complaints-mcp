package delivery

import (
	"context"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

// handlers binds the tool handlers to the complaint inbox.
type handlers struct {
	inbox         *service.Service
	agent         domain.Agent
	detectProject func(dir string) (string, error)
	workingDir    func() (string, error)
}

func (h *handlers) listComplaints(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	input ListComplaintsInput,
) (*mcpsdk.CallToolResult, ListComplaintsOutput, error) {
	filter, err := h.listFilter(input)
	if err != nil {
		return nil, ListComplaintsOutput{}, err
	}

	page, err := h.inbox.List(ctx, filter)
	if err != nil {
		return nil, ListComplaintsOutput{}, explain(toolList, "", err)
	}

	output := newListing(page)
	text := &mcpsdk.TextContent{Text: listingText(output)}

	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{text}}, output, nil
}

func (h *handlers) listFilter(input ListComplaintsInput) (service.Filter, error) {
	filter, err := service.NewFilter(input.Project, input.Status, input.Severity, input.Query, input.Limit)
	if err != nil {
		return service.Filter{}, explain(toolList, "", err)
	}

	return filter, nil
}

func (h *handlers) getComplaint(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	input GetComplaintInput,
) (*mcpsdk.CallToolResult, GetComplaintOutput, error) {
	id, err := domain.ParseComplaintID(input.ID)
	if err != nil {
		return nil, GetComplaintOutput{}, explain(toolGet, input.ID, err)
	}

	complaint, err := h.inbox.Get(ctx, id)
	if err != nil {
		return nil, GetComplaintOutput{}, explain(toolGet, input.ID, err)
	}

	return nil, GetComplaintOutput{Complaint: newComplaint(complaint)}, nil
}

func (h *handlers) fileComplaint(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	input FileComplaintInput,
) (*mcpsdk.CallToolResult, FileComplaintOutput, error) {
	draft, err := h.draft(input)
	if err != nil {
		return nil, FileComplaintOutput{}, err
	}

	complaint, folded, err := h.inbox.File(ctx, draft)
	if err != nil {
		return nil, FileComplaintOutput{}, explain(toolFile, "", err)
	}

	return nil, FileComplaintOutput{
		Complaint: newComplaint(complaint),
		Folded:    folded,
		Message:   filedMessage(complaint, folded),
	}, nil
}

func (h *handlers) draft(input FileComplaintInput) (domain.Draft, error) {
	project, err := h.project(input.Project)
	if err != nil {
		return domain.Draft{}, err
	}

	agent, err := domain.ParseAgent(firstNonBlank(input.Agent, h.agent.Get()))
	if err != nil {
		return domain.Draft{}, explain(toolFile, "", err)
	}

	severity, err := domain.ParseSeverity(input.Severity)
	if err != nil {
		return domain.Draft{}, explain(toolFile, "", err)
	}

	return domain.Draft{
		Project:    project,
		Agent:      agent,
		Task:       input.Task,
		Problem:    input.Problem,
		Detail:     input.Detail,
		Suggestion: input.Suggestion,
		Source:     input.Source,
		Severity:   severity,
	}, nil
}

func (h *handlers) project(override string) (domain.Project, error) {
	if strings.TrimSpace(override) != "" {
		project, err := domain.ParseProject(override)
		if err != nil {
			return domain.Project{}, explain(toolFile, "", err)
		}

		return project, nil
	}

	dir, err := h.workingDir()
	if err != nil {
		return domain.Project{}, unknownProject("the working directory", err)
	}

	label, err := h.detectProject(dir)
	if err != nil {
		return domain.Project{}, unknownProject(dir, err)
	}

	project, err := domain.ParseProject(label)
	if err != nil {
		return domain.Project{}, unknownProject(dir, err)
	}

	return project, nil
}

func (h *handlers) resolveComplaint(
	ctx context.Context,
	_ *mcpsdk.CallToolRequest,
	input ResolveComplaintInput,
) (*mcpsdk.CallToolResult, ResolveComplaintOutput, error) {
	id, err := domain.ParseComplaintID(input.ID)
	if err != nil {
		return nil, ResolveComplaintOutput{}, explain(toolResolve, input.ID, err)
	}

	decision, err := service.ParseDecision(
		input.Status,
		input.Resolution,
		firstNonBlank(input.By, h.agent.Get()),
	)
	if err != nil {
		return nil, ResolveComplaintOutput{}, explain(toolResolve, input.ID, err)
	}

	complaint, err := h.inbox.Resolve(ctx, id, decision)
	if err != nil {
		return nil, ResolveComplaintOutput{}, explain(toolResolve, input.ID, err)
	}

	return nil, ResolveComplaintOutput{
		Complaint: newComplaint(complaint),
		Message:   resolvedMessage(complaint),
	}, nil
}

func newListing(page service.Page) ListComplaintsOutput {
	complaints := make([]ComplaintSummary, 0, len(page.Complaints))
	for _, complaint := range page.Complaints {
		complaints = append(complaints, newSummary(complaint))
	}

	return ListComplaintsOutput{Total: page.Total, Returned: len(complaints), Complaints: complaints}
}

func firstNonBlank(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}

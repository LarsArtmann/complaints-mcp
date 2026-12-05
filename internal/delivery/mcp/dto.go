package delivery

import (
	"time"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// ListComplaintsInput is the input of list_complaints.
type ListComplaintsInput struct {
	Project  string `json:"project,omitzero"  jsonschema:"Project label such as \"owner/repo\". Omit to list every project."`
	Status   string `json:"status,omitzero"   jsonschema:"Only complaints in this state: open, resolved or rejected. Omit to see every state."`
	Severity string `json:"severity,omitzero" jsonschema:"Only complaints with this severity: low, medium, high or critical. Omit to see every severity."`
	Query    string `json:"query,omitzero"    jsonschema:"Case-insensitive text to look for in the task, problem, detail, suggestion, source and resolution."`
	Limit    int    `json:"limit,omitzero"    jsonschema:"Maximum number of complaints to return, from 1 to 100. Defaults to 20."`
}

// GetComplaintInput is the input of get_complaint.
type GetComplaintInput struct {
	ID string `json:"id" jsonschema:"Id of the complaint, as returned by list_complaints."`
}

// FileComplaintInput is the input of file_complaint.
type FileComplaintInput struct {
	Task       string `json:"task"                jsonschema:"What you were doing when the problem hit you, in one or two sentences."`
	Problem    string `json:"problem"             jsonschema:"The missing, wrong or unclear information, and how it blocked or slowed you down."`
	Detail     string `json:"detail,omitzero"     jsonschema:"Context that helps reproduce the problem: what you tried, the exact error or the confusing passage."`
	Suggestion string `json:"suggestion,omitzero" jsonschema:"The information or change that would have prevented the problem."`
	Source     string `json:"source,omitzero"     jsonschema:"Where the problem lives: a file path, a document name or a URL."`
	Severity   string `json:"severity,omitzero"   jsonschema:"How much the problem blocked you: low, medium, high or critical. Defaults to medium."`
	Project    string `json:"project,omitzero"    jsonschema:"Project label such as \"owner/repo\". Omit to use the project detected from the working directory."`
	Agent      string `json:"agent,omitzero"      jsonschema:"Your name as the reporting agent, for example \"crush\". Omit to use the configured default."`
}

// ResolveComplaintInput is the input of resolve_complaint.
type ResolveComplaintInput struct {
	ID         string `json:"id"                  jsonschema:"Id of the open complaint, as returned by list_complaints."`
	Status     string `json:"status"              jsonschema:"The decision: \"resolved\" when the cause was fixed, \"rejected\" when it will not be acted on."`
	Resolution string `json:"resolution,omitzero" jsonschema:"What was done, or why the complaint is rejected."`
	By         string `json:"by,omitzero"         jsonschema:"Who decided, for example \"lars\" or \"crush\". Omit to use the configured default."`
}

// Complaint is the complete wire representation of a stored complaint.
type Complaint struct {
	ID          string     `json:"id"`
	Project     string     `json:"project"`
	Agent       string     `json:"agent"`
	Task        string     `json:"task"`
	Problem     string     `json:"problem"`
	Detail      string     `json:"detail,omitzero"`
	Suggestion  string     `json:"suggestion,omitzero"`
	Source      string     `json:"source,omitzero"`
	Severity    string     `json:"severity"`
	Status      string     `json:"status"`
	Occurrences int        `json:"occurrences"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	ResolvedAt  *time.Time `json:"resolvedAt,omitzero"`
	ResolvedBy  string     `json:"resolvedBy,omitzero"`
	Resolution  string     `json:"resolution,omitzero"`
}

// ComplaintSummary is the compact wire representation of a complaint in a
// listing.
type ComplaintSummary struct {
	ID          string    `json:"id"`
	Project     string    `json:"project"`
	Agent       string    `json:"agent"`
	Status      string    `json:"status"`
	Severity    string    `json:"severity"`
	Occurrences int       `json:"occurrences"`
	Task        string    `json:"task"`
	Problem     string    `json:"problem"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// ListComplaintsOutput is the output of list_complaints.
type ListComplaintsOutput struct {
	Total      int                `json:"total"`
	Returned   int                `json:"returned"`
	Complaints []ComplaintSummary `json:"complaints"`
}

// GetComplaintOutput is the output of get_complaint.
type GetComplaintOutput struct {
	Complaint Complaint `json:"complaint"`
}

// FileComplaintOutput is the output of file_complaint.
type FileComplaintOutput struct {
	Complaint Complaint `json:"complaint"`
	Folded    bool      `json:"folded"`
	Message   string    `json:"message"`
}

// ResolveComplaintOutput is the output of resolve_complaint.
type ResolveComplaintOutput struct {
	Complaint Complaint `json:"complaint"`
	Message   string    `json:"message"`
}

func newComplaint(complaint domain.Complaint) Complaint {
	return Complaint{
		ID:          complaint.ID.String(),
		Project:     complaint.Project.String(),
		Agent:       complaint.Agent.String(),
		Task:        complaint.Task,
		Problem:     complaint.Problem,
		Detail:      complaint.Detail,
		Suggestion:  complaint.Suggestion,
		Source:      complaint.Source,
		Severity:    complaint.Severity.String(),
		Status:      complaint.Status.String(),
		Occurrences: complaint.Occurrences,
		CreatedAt:   complaint.CreatedAt,
		UpdatedAt:   complaint.UpdatedAt,
		ResolvedAt:  complaint.ResolvedAt,
		ResolvedBy:  complaint.ResolvedBy,
		Resolution:  complaint.Resolution,
	}
}

func newSummary(complaint domain.Complaint) ComplaintSummary {
	return ComplaintSummary{
		ID:          complaint.ID.String(),
		Project:     complaint.Project.String(),
		Agent:       complaint.Agent.String(),
		Status:      complaint.Status.String(),
		Severity:    complaint.Severity.String(),
		Occurrences: complaint.Occurrences,
		Task:        complaint.Task,
		Problem:     complaint.Problem,
		UpdatedAt:   complaint.UpdatedAt,
	}
}

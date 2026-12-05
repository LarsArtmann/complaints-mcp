// Package delivery exposes the complaint inbox as an MCP tool server.
package delivery

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"github.com/cockroachdb/errors"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/projectdetect"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

const (
	serverName  = "complaints-mcp"
	serverTitle = "Complaints"
	devVersion  = "dev"
	// TriagePrompt is the name of the prompt that walks the owner through
	// the open complaints.
	TriagePrompt = "triage"
)

// Options configures the tool server.
type Options struct {
	// Service is the complaint inbox the tools operate on.
	Service *service.Service
	// Agent is the label used when a caller does not name itself.
	Agent string
	// Version is reported to the client. Empty means "dev".
	Version string
	// Logger receives server activity. Logs must never reach stdout, which
	// carries the protocol.
	Logger *slog.Logger
	// DetectProject derives a project label from a directory. Nil selects
	// projectdetect.Detect.
	DetectProject func(dir string) (string, error)
	// WorkingDir returns the directory a file_complaint call without a
	// project argument is attributed to. Nil selects the process working
	// directory.
	WorkingDir func() (string, error)
}

// Server exposes the complaint inbox as MCP tools.
type Server struct {
	server *mcpsdk.Server
}

// New builds a server with the four tools and the triage prompt registered.
func New(opts Options) (*Server, error) {
	if opts.Service == nil {
		return nil, errors.New("the tool server needs a service")
	}

	if strings.TrimSpace(opts.Agent) == "" {
		opts.Agent = domain.DefaultAgent
	}

	agent, err := domain.ParseAgent(opts.Agent)
	if err != nil {
		return nil, errors.Wrap(err, "configure the default agent")
	}

	if opts.Version == "" {
		opts.Version = devVersion
	}

	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}

	if opts.DetectProject == nil {
		opts.DetectProject = projectdetect.Detect
	}

	if opts.WorkingDir == nil {
		opts.WorkingDir = os.Getwd
	}

	server := mcpsdk.NewServer(
		&mcpsdk.Implementation{Name: serverName, Title: serverTitle, Version: opts.Version},
		&mcpsdk.ServerOptions{Instructions: instructions, Logger: opts.Logger},
	)
	bound := &handlers{
		inbox:         opts.Service,
		agent:         agent,
		detectProject: opts.DetectProject,
		workingDir:    opts.WorkingDir,
	}

	if err := registerFeatures(server, bound); err != nil {
		return nil, err
	}

	return &Server{server: server}, nil
}

func registerFeatures(server *mcpsdk.Server, bound *handlers) error {
	list, err := listComplaintsTool()
	if err != nil {
		return errors.Wrap(err, "define the list_complaints tool")
	}

	get, err := getComplaintTool()
	if err != nil {
		return errors.Wrap(err, "define the get_complaint tool")
	}

	file, err := fileComplaintTool()
	if err != nil {
		return errors.Wrap(err, "define the file_complaint tool")
	}

	resolve, err := resolveComplaintTool()
	if err != nil {
		return errors.Wrap(err, "define the resolve_complaint tool")
	}

	mcpsdk.AddTool(server, list, bound.listComplaints)
	mcpsdk.AddTool(server, get, bound.getComplaint)
	mcpsdk.AddTool(server, file, bound.fileComplaint)
	mcpsdk.AddTool(server, resolve, bound.resolveComplaint)
	server.AddPrompt(&mcpsdk.Prompt{
		Name:        TriagePrompt,
		Title:       "Triage the inbox",
		Description: "Walk through the open complaints, newest first, and record a decision for each.",
	}, triage)

	return nil
}

func triage(context.Context, *mcpsdk.GetPromptRequest) (*mcpsdk.GetPromptResult, error) {
	return &mcpsdk.GetPromptResult{
		Description: "Walk through the open complaints and record a decision for each.",
		Messages: []*mcpsdk.PromptMessage{
			{Role: mcpsdk.Role("user"), Content: &mcpsdk.TextContent{Text: triagePromptText}},
		},
	}, nil
}

// Run serves one client over stdin and stdout until the client disconnects
// or ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	return errors.Wrap(s.server.Run(ctx, &mcpsdk.StdioTransport{}), "run the MCP server")
}

// SDK returns the underlying SDK server, for tests that connect a client
// over another transport.
func (s *Server) SDK() *mcpsdk.Server {
	return s.server
}

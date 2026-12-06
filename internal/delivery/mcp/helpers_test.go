package delivery_test

import (
	"context"
	"encoding/json/v2"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	delivery "github.com/larsartmann/complaints-mcp/internal/delivery/mcp"
	"github.com/larsartmann/complaints-mcp/internal/repo"
	"github.com/larsartmann/complaints-mcp/internal/service"
)

const (
	detectedProject = "acme/widget"
	defaultAgent    = "crush"
	testVersion     = "test"
)

type harness struct {
	session *mcpsdk.ClientSession
	inbox   *service.Service
	dir     string
}

type reply struct {
	result *mcpsdk.CallToolResult
	text   string
}

func (r reply) failed() bool {
	return r.result.IsError
}

func newHarness() *harness {
	GinkgoHelper()

	return newHarnessWith(delivery.Options{})
}

func newHarnessWith(options delivery.Options) *harness {
	GinkgoHelper()

	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)

	dir := GinkgoT().TempDir()
	store, err := repo.Open(dir, nil)
	Expect(err).NotTo(HaveOccurred())

	if options.Service == nil {
		options.Service = service.New(store)
	}

	if options.Agent == "" {
		options.Agent = defaultAgent
	}

	if options.Version == "" {
		options.Version = testVersion
	}

	if options.DetectProject == nil {
		options.DetectProject = func(string) (string, error) {
			return detectedProject, nil
		}
	}

	if options.WorkingDir == nil {
		options.WorkingDir = func() (string, error) {
			return "/work/acme/widget", nil
		}
	}

	server, err := delivery.New(options)
	Expect(err).NotTo(HaveOccurred())

	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	serverSession, err := server.SDK().Connect(ctx, serverTransport, nil)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(serverSession.Close)

	session, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "test"}, nil).
		Connect(ctx, clientTransport, nil)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(session.Close)

	return &harness{session: session, inbox: service.New(store), dir: dir}
}

func (h *harness) call(name string, arguments map[string]any) reply {
	GinkgoHelper()

	result, err := h.session.CallTool(GinkgoT().Context(), &mcpsdk.CallToolParams{Name: name, Arguments: arguments})
	Expect(err).NotTo(HaveOccurred())

	return reply{result: result, text: textOf(result)}
}

func (h *harness) file(arguments map[string]any) delivery.FileComplaintOutput {
	GinkgoHelper()

	answer := h.call("file_complaint", arguments)
	Expect(answer.failed()).To(BeFalse(), answer.text)

	var output delivery.FileComplaintOutput
	Expect(json.Unmarshal([]byte(answer.text), &output)).To(Succeed())

	return output
}

func (h *harness) fileTask(task, problem string) delivery.FileComplaintOutput {
	GinkgoHelper()

	return h.file(map[string]any{"task": task, "problem": problem})
}

func (h *harness) lines() []string {
	GinkgoHelper()

	answer := h.call("list_complaints", nil)
	Expect(answer.failed()).To(BeFalse(), answer.text)

	return strings.Split(answer.text, "\n")
}

func textOf(result *mcpsdk.CallToolResult) string {
	GinkgoHelper()

	return joinedText(result.Content)
}

func joinedText(contents []mcpsdk.Content) string {
	parts := make([]string, 0, len(contents))
	for _, content := range contents {
		if text, ok := content.(*mcpsdk.TextContent); ok {
			parts = append(parts, text.Text)
		}
	}

	return strings.Join(parts, "\n")
}

package delivery_test

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/cockroachdb/errors"
	delivery "github.com/larsartmann/complaints-mcp/internal/delivery/mcp"
	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The complaint tool server", func() {
	var harness *harness

	BeforeEach(func() {
		harness = newHarness()
	})

	Describe("advertising its surface", func() {
		It("offers four tools with honest annotations", func() {
			list, err := harness.session.ListTools(GinkgoT().Context(), nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(toolNames(list.Tools)).To(ConsistOf(
				"list_complaints", "get_complaint", "file_complaint", "resolve_complaint",
			))

			for _, name := range []string{"list_complaints", "get_complaint"} {
				tool := harness.tool(name)
				Expect(tool.Title).NotTo(BeEmpty())
				Expect(tool.Annotations.ReadOnlyHint).To(BeTrue())
				Expect(tool.Annotations.OpenWorldHint).To(notPointingAtTrue())
			}

			file := harness.tool("file_complaint").Annotations
			Expect(file.ReadOnlyHint).To(BeFalse())
			Expect(file.DestructiveHint).To(notPointingAtTrue())

			resolve := harness.tool("resolve_complaint").Annotations
			Expect(resolve.ReadOnlyHint).To(BeFalse())
			Expect(resolve.DestructiveHint).To(pointingAtTrue())
		})

		It("states the limits and choices of the domain in its arguments", func() {
			file := harness.tool("file_complaint")
			Expect(requiredFields(file)).To(ConsistOf("task", "problem"))
			Expect(property(file, "problem")["maxLength"]).To(Equal(float64(domain.MaxProblemLength)))
			Expect(property(file, "task")["maxLength"]).To(Equal(float64(domain.MaxTaskLength)))
			Expect(property(file, "source")["maxLength"]).To(Equal(float64(domain.MaxSourceLength)))
			Expect(property(file, "severity")["enum"]).To(ConsistOf("low", "medium", "high", "critical"))

			list := harness.tool("list_complaints")
			Expect(requiredFields(list)).To(BeEmpty())
			Expect(property(list, "limit")["maximum"]).To(Equal(float64(service.MaxLimit)))
			Expect(property(list, "limit")["default"]).To(Equal(float64(service.DefaultLimit)))
			Expect(property(list, "status")["enum"]).To(ConsistOf("open", "resolved", "rejected"))
			Expect(property(harness.tool("resolve_complaint"), "status")["enum"]).To(
				ConsistOf("resolved", "rejected"),
			)
		})

		It("introduces itself and offers a triage prompt", func() {
			Expect(harness.session.InitializeResult().Instructions).To(ContainSubstring("file_complaint"))
			Expect(harness.session.InitializeResult().Instructions).To(ContainSubstring("list_complaints"))

			prompts, err := harness.session.ListPrompts(GinkgoT().Context(), nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(promptNames(prompts.Prompts)).To(ConsistOf(delivery.TriagePrompt))

			triage, err := harness.session.GetPrompt(
				GinkgoT().Context(),
				&mcpsdk.GetPromptParams{Name: delivery.TriagePrompt},
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(triage.Messages).To(HaveLen(1))
			Expect(textOfPrompt(triage)).To(ContainSubstring("resolve_complaint"))
		})
	})

	Describe("filing a complaint", func() {
		It("stores it with the detected project and the configured agent", func() {
			output := harness.fileTask("Register the server in Crush", "The README lacks a crushrc example")

			Expect(output.Folded).To(BeFalse())
			Expect(output.Message).To(ContainSubstring("Filed as complaint"))
			Expect(output.Complaint.Project).To(Equal(detectedProject))
			Expect(output.Complaint.Agent).To(Equal(defaultAgent))
			Expect(output.Complaint.Status).To(Equal("open"))
			Expect(output.Complaint.Severity).To(Equal("medium"))
			Expect(output.Complaint.Occurrences).To(Equal(1))
			Expect(output.Complaint.ID).NotTo(BeEmpty())
		})

		It("keeps the arguments that name the project, the agent, the severity and the context", func() {
			output := harness.file(map[string]any{
				"task":       "t",
				"problem":    "p",
				"project":    "other/project",
				"agent":      "claude",
				"severity":   "critical",
				"detail":     "d",
				"suggestion": "s",
				"source":     "docs/README.md",
			})

			Expect(output.Complaint.Project).To(Equal("other/project"))
			Expect(output.Complaint.Agent).To(Equal("claude"))
			Expect(output.Complaint.Severity).To(Equal("critical"))
			Expect(output.Complaint.Detail).To(Equal("d"))
			Expect(output.Complaint.Suggestion).To(Equal("s"))
			Expect(output.Complaint.Source).To(Equal("docs/README.md"))
		})

		It("folds a repeated problem into the open complaint", func() {
			first := harness.fileTask("First task", "README lacks an example")
			second := harness.fileTask("Second task", "readme   LACKS\nan example")

			Expect(second.Folded).To(BeTrue())
			Expect(second.Complaint.ID).To(Equal(first.Complaint.ID))
			Expect(second.Complaint.Occurrences).To(Equal(2))
			Expect(second.Message).To(ContainSubstring("reported 2 times"))
		})

		It("names the correction when the project cannot be detected", func() {
			harness = newHarnessWith(delivery.Options{
				DetectProject: func(string) (string, error) {
					return "", errors.New("no git repository")
				},
			})

			answer := harness.call("file_complaint", map[string]any{"task": "t", "problem": "p"})

			Expect(answer.failed()).To(BeTrue())
			Expect(answer.text).To(ContainSubstring("could not detect a project"))
			Expect(answer.text).To(ContainSubstring("owner/repo"))
		})

		It("names the field to correct when the task is empty", func() {
			answer := harness.call("file_complaint", map[string]any{"task": "  ", "problem": "p"})

			Expect(answer.failed()).To(BeTrue())
			Expect(answer.text).To(ContainSubstring("task"))
			Expect(answer.text).To(ContainSubstring("file_complaint"))
		})

		It("rejects an over-long problem before storing anything", func() {
			answer := harness.call("file_complaint", map[string]any{
				"task":    "t",
				"problem": strings.Repeat("x", domain.MaxProblemLength+1),
			})

			Expect(answer.failed()).To(BeTrue())
			Expect(storedCount(harness)).To(Equal(0))
		})
	})

	Describe("listing complaints", func() {
		It("returns one line per complaint, newest first and regardless of status", func() {
			first := harness.fileTask("First task", "first problem")
			second := harness.fileTask("Second task", "second problem")
			harness.resolve(second.Complaint.ID, "resolved")

			lines := harness.lines()

			Expect(lines).To(HaveLen(3))
			Expect(lines[0]).To(Equal(
				"Showing 2 of 2 matching complaints, newest first. Read one in full with get_complaint <id>.",
			))
			Expect(lines[1]).To(ContainSubstring(second.Complaint.ID))
			Expect(lines[1]).To(ContainSubstring("resolved"))
			Expect(lines[2]).To(ContainSubstring(first.Complaint.ID))
			Expect(lines[2]).To(ContainSubstring("open"))
		})

		It("narrows the listing to the requested complaints", func() {
			first := harness.fileTask("First task", "first problem")
			second := harness.fileTask("Second task", "second problem")
			harness.resolve(second.Complaint.ID, "rejected")

			open := harness.call("list_complaints", map[string]any{"status": "open"})
			Expect(open.text).To(ContainSubstring("Showing 1 of 1 matching complaints"))
			Expect(open.text).To(ContainSubstring(first.Complaint.ID))
			Expect(open.text).NotTo(ContainSubstring(second.Complaint.ID))

			closed := harness.call("list_complaints", map[string]any{"status": "rejected"})
			Expect(closed.text).To(ContainSubstring(second.Complaint.ID))

			byText := harness.call("list_complaints", map[string]any{"query": "SECOND problem"})
			Expect(byText.text).To(ContainSubstring(second.Complaint.ID))
			Expect(byText.text).NotTo(ContainSubstring(first.Complaint.ID))

			byProject := harness.call("list_complaints", map[string]any{"project": "ACME/Widget"})
			Expect(byTextByProject(byProject)).To(Equal(2))
		})

		It("caps the listing and reports the total", func() {
			for index := range service.DefaultLimit + 5 {
				harness.fileTask("Repeated task", fmt.Sprintf("problem %d", index))
			}

			lines := harness.lines()

			Expect(lines).To(HaveLen(service.DefaultLimit + 1))
			Expect(lines[0]).To(ContainSubstring(
				fmt.Sprintf("Showing %d of %d matching complaints", service.DefaultLimit, service.DefaultLimit+5),
			))
		})

		It("says so when nothing matches", func() {
			Expect(harness.lines()).To(Equal([]string{"No complaint matches. File one with file_complaint."}))
		})
	})

	Describe("reading a complaint", func() {
		It("returns one complaint in full", func() {
			filed := harness.fileTask("Register the server", "README lacks an example")

			answer := harness.call("get_complaint", map[string]any{"id": filed.Complaint.ID})

			Expect(answer.failed()).To(BeFalse())
			Expect(answer.text).To(ContainSubstring(filed.Complaint.ID))
			Expect(answer.text).To(ContainSubstring("Register the server"))
		})

		DescribeTable("explains an id it cannot read",
			func(id string, expected string) {
				answer := harness.call("get_complaint", map[string]any{"id": id})

				Expect(answer.failed()).To(BeTrue())
				Expect(answer.text).To(ContainSubstring(expected))
			},
			Entry("malformed", "not-a-uuid", "invalid argument"),
			Entry("unknown", "0190f0aa-7c2b-7cc0-8f3a-2b1d5e6c9a10", "no complaint has the id"),
		)
	})

	Describe("resolving a complaint", func() {
		It("closes an open complaint with the decision of the caller", func() {
			filed := harness.fileTask("Register the server", "README lacks an example")

			answer := harness.call("resolve_complaint", map[string]any{
				"id":         filed.Complaint.ID,
				"status":     "resolved",
				"resolution": "Added the example",
				"by":         "lars",
			})

			Expect(answer.failed()).To(BeFalse(), answer.text)

			var output delivery.ResolveComplaintOutput
			Expect(json.Unmarshal([]byte(answer.text), &output)).To(Succeed())
			Expect(output.Complaint.Status).To(Equal("resolved"))
			Expect(output.Complaint.Resolution).To(Equal("Added the example"))
			Expect(output.Complaint.ResolvedBy).To(Equal("lars"))
			Expect(output.Complaint.ResolvedAt).NotTo(BeNil())
		})

		It("records the configured agent when the caller does not name itself", func() {
			filed := harness.fileTask("Register the server", "README lacks an example")

			answer := harness.call("resolve_complaint", map[string]any{"id": filed.Complaint.ID, "status": "rejected"})

			Expect(answer.failed()).To(BeFalse(), answer.text)
			Expect(answer.text).To(ContainSubstring(`"resolvedBy":"crush"`))
		})

		It("refuses to close a complaint twice", func() {
			filed := harness.fileTask("Register the server", "README lacks an example")
			harness.resolve(filed.Complaint.ID, "resolved")

			again := harness.call("resolve_complaint", map[string]any{"id": filed.Complaint.ID, "status": "resolved"})

			Expect(again.failed()).To(BeTrue())
			Expect(again.text).To(ContainSubstring("already resolved"))
			Expect(again.text).To(ContainSubstring("status=open"))
		})

		It("rejects a decision the schema does not allow", func() {
			filed := harness.fileTask("Register the server", "README lacks an example")

			answer := harness.call("resolve_complaint", map[string]any{"id": filed.Complaint.ID, "status": "done"})

			Expect(answer.failed()).To(BeTrue())
		})
	})
})

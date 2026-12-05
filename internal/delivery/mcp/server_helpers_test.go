package delivery_test

import (
	"fmt"
	"strings"

	"github.com/larsartmann/complaints-mcp/internal/service"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

func notPointingAtTrue() types.GomegaMatcher {
	return WithTransform(func(hint *bool) bool {
		return hint == nil || *hint
	}, BeFalse())
}

func pointingAtTrue() types.GomegaMatcher {
	return WithTransform(func(hint *bool) bool {
		return hint != nil && *hint
	}, BeTrue())
}

func toolNames(tools []*mcpsdk.Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}

	return names
}

func promptNames(prompts []*mcpsdk.Prompt) []string {
	names := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		names = append(names, prompt.Name)
	}

	return names
}

func textOfPrompt(result *mcpsdk.GetPromptResult) string {
	parts := make([]string, 0, len(result.Messages))
	for _, message := range result.Messages {
		if text, ok := message.Content.(*mcpsdk.TextContent); ok {
			parts = append(parts, text.Text)
		}
	}

	return strings.Join(parts, "\n")
}

func requiredFields(tool *mcpsdk.Tool) []string {
	schema, ok := tool.InputSchema.(map[string]any)
	Expect(ok).To(BeTrue())

	required, _ := schema["required"].([]any)

	names := make([]string, 0, len(required))
	for _, name := range required {
		names = append(names, fmt.Sprint(name))
	}

	return names
}

func property(tool *mcpsdk.Tool, name string) map[string]any {
	GinkgoHelper()

	schema, ok := tool.InputSchema.(map[string]any)
	Expect(ok).To(BeTrue())
	properties, ok := schema["properties"].(map[string]any)
	Expect(ok).To(BeTrue())
	found, ok := properties[name].(map[string]any)
	Expect(ok).To(BeTrue())

	return found
}

func (h *harness) tool(name string) *mcpsdk.Tool {
	GinkgoHelper()

	list, err := h.session.ListTools(GinkgoT().Context(), nil)
	Expect(err).NotTo(HaveOccurred())

	for _, tool := range list.Tools {
		if tool.Name == name {
			return tool
		}
	}

	Fail("no tool named " + name)

	return nil
}

func (h *harness) resolve(id, status string) {
	GinkgoHelper()

	answer := h.call("resolve_complaint", map[string]any{"id": id, "status": status})
	Expect(answer.failed()).To(BeFalse(), answer.text)
}

func storedCount(h *harness) int {
	GinkgoHelper()

	page, err := h.inbox.List(GinkgoT().Context(), service.Filter{Limit: service.MaxLimit})
	Expect(err).NotTo(HaveOccurred())

	return page.Total
}

func byTextByProject(answer reply) int {
	GinkgoHelper()

	return len(strings.Split(answer.text, "\n")) - 1
}

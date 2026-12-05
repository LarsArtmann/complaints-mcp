package delivery_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/larsartmann/complaints-mcp/internal/config"
)

const remoteURL = "git@github.com:acme/widget.git"

// stdioBinary is the freshly built complaints-mcp binary of the suite.
var stdioBinary string

var _ = BeforeSuite(func() {
	if testing.Short() {
		Skip("skipping the binary build in short mode")
	}

	dir, err := os.MkdirTemp("", "complaints-mcp-stdio-")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = os.RemoveAll(dir) })

	stdioBinary = filepath.Join(dir, "complaints-mcp")
	build := exec.Command("go", "build", "-o", stdioBinary, "./cmd/complaints-mcp")

	build.Dir = filepath.Join("..", "..", "..")
	if output, err := build.CombinedOutput(); err != nil {
		Fail(fmt.Sprintf("building the binary: %v\n%s", err, output))
	}
})

var _ = Describe("The complaints-mcp binary over stdio", func() {
	It("serves a client that starts it without arguments from inside a project", func() {
		session, ctx, dataDir, stderr := start(stdioBinary, nil)

		list, err := session.ListTools(ctx, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(toolNames(list.Tools)).To(HaveLen(4))

		result, err := session.CallTool(ctx, &mcpsdk.CallToolParams{
			Name:      "file_complaint",
			Arguments: map[string]any{"task": "Register the server", "problem": "README lacks an example"},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.IsError).To(BeFalse(), textOf(result))
		Expect(textOf(result)).To(ContainSubstring("acme/widget"))

		files, err := filepath.Glob(filepath.Join(dataDir, "*.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(files).To(HaveLen(1))
		info, err := os.Stat(files[0])
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(fsFileMode(0o600)))
		Expect(stderr.String()).NotTo(ContainSubstring("panic"))
	})

	It("serves a client that starts it with the serve command and an agent", func() {
		session, ctx, _, _ := start(stdioBinary, []string{"serve", "--agent", "claude"})

		result, err := session.CallTool(ctx, &mcpsdk.CallToolParams{
			Name:      "file_complaint",
			Arguments: map[string]any{"task": "t", "problem": "p", "project": "x/y"},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(result.IsError).To(BeFalse(), textOf(result))
		Expect(textOf(result)).To(ContainSubstring(`"agent":"claude"`))
	})
})

// runGit runs git with args inside dir and fails the spec when it errors.
func runGit(dir string, args ...string) {
	GinkgoHelper()

	command := exec.CommandContext(GinkgoT().Context(), "git", args...)
	command.Dir = dir

	if output, err := command.CombinedOutput(); err != nil {
		Fail(fmt.Sprintf("git %s: %v\n%s", strings.Join(args, " "), err, output))
	}
}

func start(binary string, args []string) (*mcpsdk.ClientSession, context.Context, string, *syncBuffer) {
	GinkgoHelper()

	dataDir := GinkgoT().TempDir()
	project := GinkgoT().TempDir()
	runGit(project, "init", "-q")
	runGit(project, "remote", "add", "origin", remoteURL)

	workingDir := filepath.Join(project, "docs")
	Expect(os.MkdirAll(workingDir, os.ModePerm)).To(Succeed())

	ctx, cancel := context.WithCancel(context.Background())
	DeferCleanup(cancel)

	command := exec.CommandContext(ctx, binary, args...)
	command.Dir = workingDir

	command.Env = append(os.Environ(), config.EnvPrefix+"DATA_DIR="+dataDir)
	stderr := &syncBuffer{}
	command.Stderr = stderr

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "test"}, nil)

	session, err := client.Connect(ctx, &mcpsdk.CommandTransport{Command: command}, nil)
	Expect(err).NotTo(HaveOccurred(), stderr.String())
	DeferCleanup(session.Close)

	return session, ctx, dataDir, stderr
}

func fsFileMode(mode uint32) os.FileMode {
	return os.FileMode(mode)
}

type syncBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *syncBuffer) Write(data []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	return b.buffer.Write(data)
}

func (b *syncBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	return b.buffer.String()
}

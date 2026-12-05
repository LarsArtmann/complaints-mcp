package projectdetect_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/complaints-mcp/internal/projectdetect"
)

type remoteSpec struct {
	name string
	url  string
}

func newRepo(t *testing.T, remotes ...remoteSpec) string {
	t.Helper()

	dir := t.TempDir()

	if output, err := exec.CommandContext(t.Context(), "git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init %q: %v: %s", dir, err, output)
	}

	for _, remote := range remotes {
		args := []string{"-C", dir, "remote", "add", remote.name, remote.url}
		if output, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, output)
		}
	}

	return dir
}

func TestDetectRemoteURLs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "scp like url",
			url:  "git@github.com:LarsArtmann/complaints-mcp.git",
			want: "LarsArtmann/complaints-mcp",
		},
		{
			name: "https url without git suffix",
			url:  "https://github.com/LarsArtmann/complaints-mcp",
			want: "LarsArtmann/complaints-mcp",
		},
		{
			name: "ssh url with user",
			url:  "ssh://git@github.com/LarsArtmann/complaints-mcp",
			want: "LarsArtmann/complaints-mcp",
		},
		{
			name: "https url with trailing slash",
			url:  "https://github.com/LarsArtmann/complaints-mcp/",
			want: "LarsArtmann/complaints-mcp",
		},
		{
			name: "gitlab group url",
			url:  "https://gitlab.com/group/tool.git",
			want: "group/tool",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := newRepo(t, remoteSpec{name: "origin", url: tt.url})

			label, err := projectdetect.Detect(dir)
			if err != nil {
				t.Fatalf("Detect(%q) error = %v", dir, err)
			}

			if label != tt.want {
				t.Fatalf("Detect(%q) = %q, want %q", dir, label, tt.want)
			}
		})
	}
}

func TestDetectPrefersOrigin(t *testing.T) {
	t.Parallel()

	dir := newRepo(
		t,
		remoteSpec{name: "upstream", url: "https://github.com/other/upstream.git"},
		remoteSpec{name: "origin", url: "git@github.com:LarsArtmann/complaints-mcp.git"},
	)

	label, err := projectdetect.Detect(dir)
	if err != nil {
		t.Fatalf("Detect(%q) error = %v", dir, err)
	}

	want := "LarsArtmann/complaints-mcp"
	if label != want {
		t.Fatalf("Detect(%q) = %q, want %q", dir, label, want)
	}
}

func TestDetectFallsBackToRootBaseName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		remotes []remoteSpec
	}{
		{
			name: "no remote",
		},
		{
			name:    "local path remote",
			remotes: []remoteSpec{{name: "origin", url: "/home/lars/projects/tool"}},
		},
		{
			name:    "remote url with fewer than two path segments",
			remotes: []remoteSpec{{name: "origin", url: "https://github.com/tool"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := newRepo(t, tt.remotes...)
			want := filepath.Base(dir)

			label, err := projectdetect.Detect(dir)
			if err != nil {
				t.Fatalf("Detect(%q) error = %v", dir, err)
			}

			if label != want {
				t.Fatalf("Detect(%q) = %q, want %q", dir, label, want)
			}
		})
	}
}

func TestDetectOutsideGitRepository(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "solo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", dir, err)
	}

	label, err := projectdetect.Detect(dir)
	if err != nil {
		t.Fatalf("Detect(%q) error = %v", dir, err)
	}

	if label != "solo" {
		t.Fatalf("Detect(%q) = %q, want %q", dir, label, "solo")
	}
}

func TestDetectEmptyAndDotMeanCurrentDirectory(t *testing.T) {
	dir := newRepo(t, remoteSpec{name: "origin", url: "git@github.com:LarsArtmann/complaints-mcp.git"})
	t.Chdir(dir)

	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "empty dir means current directory", dir: "", want: "LarsArtmann/complaints-mcp"},
		{name: "dot means current directory", dir: ".", want: "LarsArtmann/complaints-mcp"},
	}

	for _, tt := range tests {
		label, err := projectdetect.Detect(tt.dir)
		if err != nil {
			t.Fatalf("%s: Detect(%q) error = %v", tt.name, tt.dir, err)
		}

		if label != tt.want {
			t.Fatalf("%s: Detect(%q) = %q, want %q", tt.name, tt.dir, label, tt.want)
		}
	}
}

func TestDetectErrors(t *testing.T) {
	t.Parallel()

	t.Run("nonexistent path is an error", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "missing")

		if _, err := projectdetect.Detect(dir); err == nil {
			t.Fatalf("Detect(%q) error = nil, want an error", dir)
		}
	})

	t.Run("file path is not a directory", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()

		file := filepath.Join(dir, "notes.txt")
		if err := os.WriteFile(file, []byte("notes"), 0o644); err != nil {
			t.Fatalf("WriteFile(%q) error = %v", file, err)
		}

		_, err := projectdetect.Detect(file)
		if !errors.Is(err, projectdetect.ErrNotADirectory) {
			t.Fatalf("Detect(%q) error = %v, want ErrNotADirectory", file, err)
		}
	})

	t.Run("root path is an error", func(t *testing.T) {
		t.Parallel()

		if _, err := projectdetect.Detect("/"); err == nil {
			t.Fatal("Detect(\"/\") error = nil, want an error")
		}
	})
}

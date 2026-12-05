// Package projectdetect derives the project label of a directory.
package projectdetect

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/cockroachdb/errors"

	"github.com/larsartmann/complaints-mcp/internal/domain"
)

// ErrNotADirectory reports a path that is not an existing directory.
var ErrNotADirectory = errors.New("not a directory")

const (
	ownerRepoSegmentCount = 2
	gitTimeout            = 5 * time.Second
	originRemote          = "remote.origin.url"
	remoteURLPattern      = `^remote\..*\.url$`
)

// Detect returns the project label of dir.
// The label is "owner/repo" when the enclosing git repository has a remote URL
// with a host and at least two path segments, the base name of the repository
// root when it has no usable remote, and the base name of dir itself when dir
// lies outside any git repository.
func Detect(dir string) (string, error) {
	if dir == "" {
		dir = "."
	}

	if err := checkDirectory(dir); err != nil {
		return "", err
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", errors.Wrapf(err, "dir %q: resolving absolute path", dir)
	}

	label := filepath.Base(absDir)
	if root := findGitRoot(absDir); root != "" {
		label = repositoryLabel(root)
	}

	return validateLabel(dir, label)
}

func checkDirectory(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return errors.Wrapf(err, "dir %q: stat", dir)
	}

	if !info.IsDir() {
		return errors.Wrapf(ErrNotADirectory, "dir %q", dir)
	}

	return nil
}

func findGitRoot(dir string) string {
	current := dir
	for {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current
		}

		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}

		current = parent
	}
}

func repositoryLabel(root string) string {
	if label := ownerRepo(remoteURL(root)); label != "" {
		return label
	}

	return filepath.Base(root)
}

// remoteURL returns the URL of the origin remote of the git repository at
// root, or the URL of the first remote that has one when there is no origin.
func remoteURL(root string) string {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()

	output, err := gitConfigURLs(ctx, root)
	if err != nil {
		return ""
	}

	return pickRemoteURL(string(output))
}

func gitConfigURLs(ctx context.Context, root string) ([]byte, error) {
	//nolint:gosec // git runs with fixed arguments; root is a resolved directory path
	output, err := exec.CommandContext(ctx, "git", "-C", root, "config", "--get-regexp", remoteURLPattern).Output()

	return output, errors.Wrapf(err, "git config in %q", root)
}

func pickRemoteURL(configOutput string) string {
	first := ""

	for line := range strings.SplitSeq(configOutput, "\n") {
		name, url, found := strings.Cut(line, " ")
		if !found || url == "" {
			continue
		}

		if name == originRemote {
			return url
		}

		if first == "" {
			first = url
		}
	}

	return first
}

func ownerRepo(remoteURL string) string {
	if host, path, ok := scpLikeParts(remoteURL); ok {
		return ownerRepoFrom(host, path)
	}

	parsed, err := url.Parse(remoteURL)
	if err != nil {
		return ""
	}

	return ownerRepoFrom(parsed.Host, parsed.Path)
}

func scpLikeParts(remoteURL string) (string, string, bool) {
	if strings.Contains(remoteURL, "://") {
		return "", "", false
	}

	colon := strings.Index(remoteURL, ":")
	if colon <= 0 {
		return "", "", false
	}

	host := remoteURL[:colon]
	path := remoteURL[colon+1:]

	if at := strings.LastIndex(host, "@"); at >= 0 {
		host = host[at+1:]
	}

	if host == "" || !strings.Contains(path, "/") {
		return "", "", false
	}

	return host, path, true
}

func ownerRepoFrom(host string, path string) string {
	if host == "" {
		return ""
	}

	path = strings.TrimRight(path, "/")
	path = strings.TrimSuffix(path, ".git")
	path = strings.Trim(path, "/")

	segments := strings.Split(path, "/")
	if len(segments) < ownerRepoSegmentCount {
		return ""
	}

	owner := segments[len(segments)-ownerRepoSegmentCount]
	repo := segments[len(segments)-1]

	if owner == "" || repo == "" {
		return ""
	}

	return owner + "/" + repo
}

func validateLabel(dir string, label string) (string, error) {
	if !validLabel(label) {
		return "", errors.Newf("dir %q: could not derive project label %q", dir, label)
	}

	return label, nil
}

func validLabel(label string) bool {
	trimmed := strings.TrimSpace(label)

	if trimmed == "" || trimmed == "." || trimmed == string(filepath.Separator) {
		return false
	}

	if filepath.VolumeName(trimmed) == trimmed {
		return false
	}

	return len(trimmed) <= domain.MaxLabelLength
}

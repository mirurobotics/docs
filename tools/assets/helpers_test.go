package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func newRepo(t *testing.T) repo {
	t.Helper()
	r := repo{dir: t.TempDir()}
	gitRun(t, r, "init", "--quiet", "--initial-branch=main")
	return r
}

func gitRun(t *testing.T, r repo, args ...string) string {
	t.Helper()
	base := []string{
		"-c", "user.name=test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false",
	}
	cmd := exec.Command("git", append(base, args...)...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func commit(t *testing.T, r repo, files map[string]string) string {
	t.Helper()
	writeFiles(t, r.dir, files)
	gitRun(t, r, "add", "--all", "--force")
	gitRun(t, r, "commit", "--quiet", "--allow-empty", "--message", "test")
	return gitRun(t, r, "rev-parse", "HEAD")
}

func imagesBranch(t *testing.T, r repo, files map[string]string) string {
	t.Helper()
	head := gitRun(t, r, "rev-parse", "--abbrev-ref", "HEAD")
	gitRun(t, r, "checkout", "--quiet", "--orphan", "images")
	gitRun(t, r, "rm", "-r", "--quiet", "--cached", "--ignore-unmatch", ".")
	gitRun(t, r, "clean", "-fdxq")
	commit(t, r, files)
	gitRun(t, r, "checkout", "--quiet", head)
	return "images"
}

type fakeSite map[string]bool

func (f fakeSite) has(_ context.Context, key string) (bool, error) {
	if key == "docs/broken.png" {
		return false, os.ErrDeadlineExceeded
	}
	return f[key], nil
}

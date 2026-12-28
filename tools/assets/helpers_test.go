package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type (
	filePath  = string
	testFiles = map[filePath]string
)

func newRepo(t *testing.T) repo {
	t.Helper()
	repository := repo{dir: t.TempDir()}
	gitRun(t, repository, "init", "--quiet", "--initial-branch=main")
	return repository
}

func imagesBranch(t *testing.T, repository repo, files testFiles) string {
	t.Helper()
	head := gitRun(t, repository, "rev-parse", "--abbrev-ref", "HEAD")
	gitRun(t, repository, "checkout", "--quiet", "--orphan", "images")
	gitRun(t, repository, "rm", "-r", "--quiet", "--cached", "--ignore-unmatch", ".")
	gitRun(t, repository, "clean", "-fdxq")
	commit(t, repository, files)
	gitRun(t, repository, "checkout", "--quiet", head)
	return "images"
}

func commit(t *testing.T, repository repo, files testFiles) string {
	t.Helper()
	writeFiles(t, repository.dir, files)
	gitRun(t, repository, "add", "--all", "--force")
	gitRun(t, repository, "commit", "--quiet", "--allow-empty", "--message", "test")
	return gitRun(t, repository, "rev-parse", "HEAD")
}

func writeFiles(t *testing.T, dir string, files testFiles) {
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

func gitRun(t *testing.T, repository repo, args ...string) string {
	t.Helper()
	base := []string{
		"-c", "user.name=test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false",
	}
	cmd := exec.Command("git", append(base, args...)...)
	cmd.Dir = repository.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

type fakeSite assetSet

func (f fakeSite) has(_ context.Context, key string) (bool, error) {
	if key == "docs/broken.png" {
		return false, os.ErrDeadlineExceeded
	}
	return f[key], nil
}

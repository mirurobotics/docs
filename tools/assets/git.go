package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type repo struct {
	dir string
}

func (r repo) changedKeys(base, head string) ([]string, error) {
	pages, err := r.paths("diff", "--name-only", "--diff-filter=AM", "-z",
		base+"..."+head, "--", "docs/")
	if err != nil {
		return nil, err
	}
	var text strings.Builder
	for _, page := range pages {
		content, err := r.read(head, page)
		if err != nil {
			return nil, err
		}
		text.Write(content)
		text.WriteByte('\n')
	}
	return assetKeys(text.String()), nil
}

func (r repo) images(ref string) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	return r.paths("ls-tree", "-r", "--name-only", "-z", ref, "--", "docs/")
}

func (r repo) read(rev, path string) ([]byte, error) {
	return r.git("show", rev+":"+path)
}

func (r repo) paths(args ...string) ([]string, error) {
	out, err := r.git(args...)
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }), nil
}

func (r repo) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s",
			strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

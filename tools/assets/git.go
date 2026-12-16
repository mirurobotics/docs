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

func (r repo) addedKeys(base, head string) ([]string, error) {
	diff, err := r.git("diff", "--unified=0", "--text", "--no-color", "--no-ext-diff",
		"--no-textconv", base+"..."+head, "--", "docs/")
	if err != nil {
		return nil, err
	}
	var added strings.Builder
	for _, line := range strings.Split(string(diff), "\n") {
		if strings.HasPrefix(line, "+") {
			added.WriteString(line + "\n")
		}
	}
	return assetKeys(added.String()), nil
}

func (r repo) images(ref string) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	out, err := r.git("ls-tree", "-r", "--name-only", "-z", ref, "--", "docs/")
	if err != nil {
		return nil, err
	}
	isNUL := func(char rune) bool { return char == 0 }
	return strings.FieldsFunc(string(out), isNUL), nil
}

func (r repo) read(rev, path string) ([]byte, error) {
	return r.git("show", rev+":"+path)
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

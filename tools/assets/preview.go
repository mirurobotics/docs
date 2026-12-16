package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func preview(r repo, images string) error {
	staged, err := r.images(images)
	if err != nil {
		return err
	}
	for _, key := range staged {
		if err := copyStaged(r, images, key); err != nil {
			return err
		}
	}
	return rewritePages(filepath.Join(r.dir, "docs"), setOf(staged))
}

func copyStaged(r repo, images, key string) error {
	content, err := r.read(images, key)
	if err != nil {
		return err
	}
	dest := filepath.Join(r.dir, "docs", "assets", filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("copy %s: %w", key, err)
	}
	if err := os.WriteFile(dest, content, 0o644); err != nil {
		return fmt.Errorf("copy %s: %w", key, err)
	}
	return nil
}

func rewritePages(root string, staged map[string]bool) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return rewritePage(path, staged)
	})
}

func rewritePage(path string, staged map[string]bool) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("rewrite %s: %w", path, err)
	}
	rewritten := rewriteStaged(string(content), staged)
	if rewritten == string(content) {
		return nil
	}
	if err := os.WriteFile(path, []byte(rewritten), 0o644); err != nil {
		return fmt.Errorf("rewrite %s: %w", path, err)
	}
	return nil
}

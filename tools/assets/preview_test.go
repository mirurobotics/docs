package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreview(t *testing.T) {
	r := newRepo(t)
	commit(t, r, map[string]string{
		"docs/page.mdx": "![n](https://assets.mirurobotics.com/docs/v04/new.png)\n" +
			"![o](https://assets.mirurobotics.com/docs/v04/old.png)",
		"docs/plain.mdx": "no images",
	})
	images := imagesBranch(t, r, map[string]string{"docs/v04/new.png": "png"})
	if err := preview(r, images); err != nil {
		t.Fatalf("preview() error: %v", err)
	}
	wantFiles := map[string]string{
		"docs/page.mdx": "![n](/assets/docs/v04/new.png)\n" +
			"![o](https://assets.mirurobotics.com/docs/v04/old.png)",
		"docs/plain.mdx":              "no images",
		"docs/assets/docs/v04/new.png": "png",
	}
	for name, want := range wantFiles {
		got, err := os.ReadFile(filepath.Join(r.dir, filepath.FromSlash(name)))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestPreview_Errors(t *testing.T) {
	t.Run("unknown images ref", func(t *testing.T) {
		r := newRepo(t)
		commit(t, r, nil)
		if err := preview(r, "missing"); err == nil {
			t.Error("preview(): want error")
		}
	})
	t.Run("assets path is a file", func(t *testing.T) {
		r := newRepo(t)
		commit(t, r, map[string]string{"docs/assets": "file"})
		images := imagesBranch(t, r, map[string]string{"docs/a.png": "png"})
		if err := preview(r, images); err == nil {
			t.Error("preview(): want error")
		}
	})
	t.Run("no docs folder", func(t *testing.T) {
		r := newRepo(t)
		commit(t, r, map[string]string{"README.md": "readme"})
		if err := preview(r, ""); err == nil {
			t.Error("preview(): want error")
		}
	})
}

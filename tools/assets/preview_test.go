package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreview(t *testing.T) {
	repository := newRepo(t)
	commit(t, repository, testFiles{
		"docs/page.mdx": "![n](https://assets.mirurobotics.com/docs/v04/new.png)\n" +
			"![o](https://assets.mirurobotics.com/docs/v04/old.png)",
		"docs/plain.mdx": "no images",
	})
	images := imagesBranch(t, repository, testFiles{"docs/v04/new.png": "png"})
	if err := preview(repository, images); err != nil {
		t.Fatalf("preview() error: %v", err)
	}
	wantFiles := testFiles{
		"docs/page.mdx": "![n](/assets/docs/v04/new.png)\n" +
			"![o](https://assets.mirurobotics.com/docs/v04/old.png)",
		"docs/plain.mdx":               "no images",
		"docs/assets/docs/v04/new.png": "png",
	}
	for name, want := range wantFiles {
		path := filepath.Join(repository.dir, filepath.FromSlash(name))
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestPreview_Errors(t *testing.T) {
	tests := []struct {
		name   string
		files  testFiles
		staged testFiles
	}{
		{
			name:   "assets path is a file",
			files:  testFiles{"docs/assets": "file"},
			staged: testFiles{"docs/a.png": "png"},
		},
		{
			name:   "image path is a folder",
			files:  testFiles{"docs/assets/docs/a.png/x": "x"},
			staged: testFiles{"docs/a.png": "png"},
		},
		{name: "no docs folder", files: testFiles{"README.md": "readme"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repository := newRepo(t)
			commit(t, repository, tc.files)
			images := imagesBranch(t, repository, tc.staged)
			if err := preview(repository, images); err == nil {
				t.Error("preview(): want error")
			}
		})
	}
}

func TestPreview_UnknownImages(t *testing.T) {
	repository := newRepo(t)
	commit(t, repository, nil)
	if err := preview(repository, "missing"); err == nil {
		t.Error("preview(): want error")
	}
}

func TestRewritePage_Unreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.mdx")
	if err := rewritePage(path, nil); err == nil {
		t.Error("rewritePage(): want error")
	}
}

package main

import (
	"reflect"
	"testing"
)

func TestRepoAddedKeys(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, map[string]string{
		"docs/old.mdx":  "![o](https://assets.mirurobotics.com/docs/old.png)\n",
		"docs/gone.mdx": "![g](https://assets.mirurobotics.com/docs/gone.png)",
	})
	writeFiles(t, repository.dir, map[string]string{
		"docs/old.mdx": "![o](https://assets.mirurobotics.com/docs/old.png)\n" +
			"![e](https://assets.mirurobotics.com/docs/edit.png)\n",
	})
	gitRun(t, repository, "rm", "--quiet", "docs/gone.mdx")
	head := commit(t, repository, map[string]string{
		"docs/new.mdx":  "![n](https://assets.mirurobotics.com/docs/new.png)",
		"other/x.mdx":   "![x](https://assets.mirurobotics.com/docs/other.png)",
		"docs/plain.md": "no images",
	})
	got, err := repository.addedKeys(base, head)
	if err != nil {
		t.Fatalf("addedKeys() error: %v", err)
	}
	want := []string{"docs/edit.png", "docs/new.png"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("addedKeys() = %v, want %v", got, want)
	}
}

func TestRepoAddedKeys_UnknownHead(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, nil)
	if _, err := repository.addedKeys(base, "missing"); err == nil {
		t.Error("addedKeys() with unknown head: want error")
	}
}

func TestRepoImages(t *testing.T) {
	repository := newRepo(t)
	commit(t, repository, map[string]string{"docs/page.mdx": "page"})
	images := imagesBranch(t, repository, map[string]string{
		"docs/v04/a.png": "a",
		"docs/v04/b.png": "b",
		"README.md":      "outside docs",
	})
	t.Run("no ref", func(t *testing.T) {
		got, err := repository.images("")
		if err != nil || got != nil {
			t.Errorf("images(\"\") = %v, %v, want nil, nil", got, err)
		}
	})
	t.Run("ref", func(t *testing.T) {
		got, err := repository.images(images)
		want := []string{"docs/v04/a.png", "docs/v04/b.png"}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("images() = %v, %v, want %v, nil", got, err, want)
		}
	})
	t.Run("unknown ref", func(t *testing.T) {
		if _, err := repository.images("missing"); err == nil {
			t.Error("images() with unknown ref: want error")
		}
	})
}

func TestRepoImages_NoneUnderDocs(t *testing.T) {
	repository := newRepo(t)
	commit(t, repository, nil)
	images := imagesBranch(t, repository, map[string]string{"README.md": "readme"})
	got, err := repository.images(images)
	if err != nil || len(got) != 0 {
		t.Errorf("images() = %v, %v, want none", got, err)
	}
}

func TestRepoRead(t *testing.T) {
	repository := newRepo(t)
	head := commit(t, repository, map[string]string{"docs/a.txt": "content"})
	got, err := repository.read(head, "docs/a.txt")
	if err != nil || string(got) != "content" {
		t.Errorf("read() = %q, %v, want %q, nil", got, err, "content")
	}
}

package main

import (
	"reflect"
	"testing"
)

func TestRepoChangedKeys(t *testing.T) {
	r := newRepo(t)
	base := commit(t, r, map[string]string{
		"docs/old.mdx": "![o](https://assets.mirurobotics.com/docs/old.png)",
	})
	head := commit(t, r, map[string]string{
		"docs/new.mdx":  "![n](https://assets.mirurobotics.com/docs/new.png)",
		"other/x.mdx":   "![x](https://assets.mirurobotics.com/docs/other.png)",
		"docs/plain.md": "no images",
	})
	got, err := r.changedKeys(base, head)
	if err != nil {
		t.Fatalf("changedKeys() error: %v", err)
	}
	if want := []string{"docs/new.png"}; !reflect.DeepEqual(got, want) {
		t.Errorf("changedKeys() = %v, want %v", got, want)
	}
}

func TestRepoChangedKeys_Errors(t *testing.T) {
	r := newRepo(t)
	base := commit(t, r, nil)
	if _, err := r.changedKeys(base, "missing"); err == nil {
		t.Error("changedKeys() with unknown head: want error")
	}
}

func TestRepoImages(t *testing.T) {
	r := newRepo(t)
	commit(t, r, map[string]string{"docs/page.mdx": "page"})
	images := imagesBranch(t, r, map[string]string{
		"docs/v04/a.png": "a",
		"docs/v04/b.png": "b",
		"README.md":      "outside docs",
	})
	t.Run("no ref", func(t *testing.T) {
		got, err := r.images("")
		if err != nil || got != nil {
			t.Errorf("images(\"\") = %v, %v, want nil, nil", got, err)
		}
	})
	t.Run("ref", func(t *testing.T) {
		got, err := r.images(images)
		want := []string{"docs/v04/a.png", "docs/v04/b.png"}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("images() = %v, %v, want %v, nil", got, err, want)
		}
	})
	t.Run("unknown ref", func(t *testing.T) {
		if _, err := r.images("missing"); err == nil {
			t.Error("images() with unknown ref: want error")
		}
	})
}

func TestRepoRead(t *testing.T) {
	r := newRepo(t)
	head := commit(t, r, map[string]string{"docs/a.txt": "content"})
	got, err := r.read(head, "docs/a.txt")
	if err != nil || string(got) != "content" {
		t.Errorf("read() = %q, %v, want %q, nil", got, err, "content")
	}
}

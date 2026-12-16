package main

import (
	"reflect"
	"testing"
)

func TestCheck(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, nil)
	commit(t, repository, map[string]string{
		"docs/page.mdx": "https://assets.mirurobotics.com/docs/new.png\n" +
			"https://assets.mirurobotics.com/docs/live.png\n" +
			"https://assets.mirurobotics.com/docs/taken.png\n" +
			"https://assets.mirurobotics.com/docs/missing.png",
	})
	images := imagesBranch(t, repository, map[string]string{
		"docs/new.png":   "new",
		"docs/taken.png": "taken",
		"docs/notes.txt": "txt",
		"docs/spare.png": "spare",
	})
	lookup := fakeSite{"docs/live.png": true, "docs/taken.png": true}
	got, err := check(t.Context(), repository, lookup, base, images)
	if err != nil {
		t.Fatalf("check() error: %v", err)
	}
	want := []result{
		{key: "docs/notes.txt", status: unsupportedType},
		{key: "docs/spare.png", status: unused},
		{key: "docs/missing.png", status: notStaged},
		{key: "docs/taken.png", status: alreadyPublished},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("check() = %v, want %v", got, want)
	}
}

func TestCheck_Errors(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, nil)
	commit(t, repository, map[string]string{
		"docs/page.mdx": "https://assets.mirurobotics.com/docs/broken.png",
	})
	tests := []struct {
		name   string
		base   string
		images string
	}{
		{name: "unknown images ref", base: base, images: "missing"},
		{name: "unknown base", base: "missing", images: ""},
		{name: "site error", base: base, images: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := check(t.Context(), repository, fakeSite{}, tc.base, tc.images)
			if err == nil {
				t.Error("check(): want error")
			}
		})
	}
}

func TestCheckKey(t *testing.T) {
	tests := []struct {
		published, staged bool
		want              status
	}{
		{published: true, staged: true, want: alreadyPublished},
		{published: false, staged: false, want: notStaged},
		{published: true, staged: false, want: upToDate},
		{published: false, staged: true, want: upToDate},
	}
	for _, tc := range tests {
		if got := checkKey(tc.published, tc.staged); got != tc.want {
			t.Errorf("checkKey(%v, %v) = %d, want %d",
				tc.published, tc.staged, got, tc.want)
		}
	}
}

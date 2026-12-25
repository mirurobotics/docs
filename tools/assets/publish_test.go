package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"
)

type fakeStore struct {
	etags map[string]string
	puts  map[string]string
}

func (f *fakeStore) find(_ context.Context, key string) (object, error) {
	if key == "docs/broken.png" {
		return object{}, errors.New("head failed")
	}
	etag, ok := f.etags[key]
	return object{exists: ok, etag: etag}, nil
}

func (f *fakeStore) putNew(
	_ context.Context, key string, body []byte, mimeType string,
) error {
	if key == "docs/reject.png" {
		return errors.New("put failed")
	}
	f.puts[key] = mimeType + ":" + string(body)
	return nil
}

func TestPublish(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, nil)
	page := pageWith(
		"new.png", "same.png", "changed.png", "live.png", "missing.png", "notes.txt",
	)
	head := commit(t, repository, map[string]string{"docs/page.mdx": page})
	staged := map[string]string{
		"docs/new.png":     "new",
		"docs/same.png":    "same",
		"docs/changed.png": "changed",
		"docs/notes.txt":   "txt",
	}
	images := imagesBranch(t, repository, staged)
	store := &fakeStore{
		etags: map[string]string{
			"docs/same.png":    md5Hex("same"),
			"docs/changed.png": md5Hex("before"),
			"docs/live.png":    md5Hex("live"),
		},
		puts: map[string]string{},
	}
	pub := publisher{repo: repository, store: store, images: images}
	got, err := publish(t.Context(), pub, base, head)
	if err != nil {
		t.Fatalf("publish() error: %v", err)
	}
	want := []result{
		{key: "docs/changed.png", status: alreadyPublished},
		{key: "docs/live.png", status: upToDate},
		{key: "docs/missing.png", status: notStaged},
		{key: "docs/new.png", status: uploaded},
		{key: "docs/notes.txt", status: unsupportedType},
		{key: "docs/same.png", status: upToDate},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("publish() = %v, want %v", got, want)
	}
	wantPuts := map[string]string{"docs/new.png": "image/png:new"}
	if !reflect.DeepEqual(store.puts, wantPuts) {
		t.Errorf("uploads = %v, want %v", store.puts, wantPuts)
	}
}

func md5Hex(content string) string {
	sum := md5.Sum([]byte(content))
	return hex.EncodeToString(sum[:])
}

func TestPublish_Errors(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, nil)
	tests := []struct {
		name    string
		image   string
		inImage bool
	}{
		{name: "head fails", image: "docs/broken.png"},
		{name: "put fails", image: "docs/reject.png", inImage: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"docs/page.mdx": pageWith(tc.image[5:])}
			if tc.inImage {
				files[tc.image] = "png"
			}
			head := commit(t, repository, files)
			store := &fakeStore{puts: map[string]string{}}
			pub := publisher{repo: repository, store: store, images: head}
			if _, err := publish(t.Context(), pub, base, head); err == nil {
				t.Error("publish(): want error")
			}
		})
	}
	t.Run("unknown base", func(t *testing.T) {
		pub := publisher{repo: repository, store: &fakeStore{}}
		if _, err := publish(t.Context(), pub, "missing", "HEAD"); err == nil {
			t.Error("publish(): want error")
		}
	})
	t.Run("unknown images ref", func(t *testing.T) {
		pub := publisher{repo: repository, store: &fakeStore{}, images: "missing"}
		if _, err := publish(t.Context(), pub, base, "HEAD"); err == nil {
			t.Error("publish(): want error")
		}
	})
}

func pageWith(names ...string) string {
	var page string
	for _, name := range names {
		page += "![i](https://assets.mirurobotics.com/docs/" + name + ")\n"
	}
	return page
}

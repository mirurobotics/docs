package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"
)

type fakeBucket struct {
	etags map[string]string
	puts  map[string]string
}

func (f *fakeBucket) etag(_ context.Context, key string) (string, bool, error) {
	if key == "docs/broken.png" {
		return "", false, errors.New("head failed")
	}
	etag, ok := f.etags[key]
	return etag, ok, nil
}

func (f *fakeBucket) putNew(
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
		"new.png", "same.png", "changed.png", "live.png", "missing.png", "icon.svg",
	)
	head := commit(t, repository, map[string]string{"docs/page.mdx": page})
	staged := map[string]string{
		"docs/new.png":     "new",
		"docs/same.png":    "same",
		"docs/changed.png": "changed",
		"docs/icon.svg":    "svg",
	}
	images := imagesBranch(t, repository, staged)
	store := &fakeBucket{
		etags: map[string]string{
			"docs/same.png":    md5Hex("same"),
			"docs/changed.png": md5Hex("before"),
			"docs/live.png":    md5Hex("live"),
		},
		puts: map[string]string{},
	}
	pub := publisher{
		repo: repository, bucket: store, images: images, staged: keysOf(staged),
	}
	got, err := publish(t.Context(), pub, base, head)
	if err != nil {
		t.Fatalf("publish() error: %v", err)
	}
	want := []result{
		{key: "docs/changed.png", status: alreadyPublished},
		{key: "docs/icon.svg", status: unsupportedType},
		{key: "docs/live.png", status: upToDate},
		{key: "docs/missing.png", status: notStaged},
		{key: "docs/new.png", status: uploaded},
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

func keysOf(files map[string]string) map[string]bool {
	keys := map[string]bool{}
	for key := range files {
		keys[key] = true
	}
	return keys
}

func TestPublish_Errors(t *testing.T) {
	repository := newRepo(t)
	base := commit(t, repository, nil)
	tests := []struct {
		name    string
		image   string
		inImage bool
		etags   map[string]string
	}{
		{name: "head fails", image: "docs/broken.png"},
		{name: "put fails", image: "docs/reject.png", inImage: true},
		{name: "staged image unreadable", image: "docs/gone.png"},
		{
			name:  "published image unreadable",
			image: "docs/gone.png",
			etags: map[string]string{"docs/gone.png": "x"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"docs/page.mdx": pageWith(tc.image[5:])}
			if tc.inImage {
				files[tc.image] = "png"
			}
			head := commit(t, repository, files)
			store := &fakeBucket{etags: tc.etags, puts: map[string]string{}}
			staged := map[string]bool{tc.image: true}
			pub := publisher{
				repo: repository, bucket: store, images: head, staged: staged,
			}
			if _, err := publish(t.Context(), pub, base, head); err == nil {
				t.Error("publish(): want error")
			}
		})
	}
	t.Run("unknown base", func(t *testing.T) {
		pub := publisher{repo: repository, bucket: &fakeBucket{}}
		if _, err := publish(t.Context(), pub, "missing", "HEAD"); err == nil {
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

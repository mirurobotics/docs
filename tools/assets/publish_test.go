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
	_ context.Context, key string, body []byte, ct string,
) error {
	if key == "docs/reject.png" {
		return errors.New("put failed")
	}
	f.puts[key] = ct + ":" + string(body)
	return nil
}

func md5Hex(content string) string {
	sum := md5.Sum([]byte(content))
	return hex.EncodeToString(sum[:])
}

func TestPublish(t *testing.T) {
	r := newRepo(t)
	base := commit(t, r, nil)
	head := commit(t, r, map[string]string{"docs/page.mdx": pageWith(
		"new.png", "same.png", "changed.png", "live.png", "missing.png", "icon.svg",
	)})
	staged := map[string]string{
		"docs/new.png": "new", "docs/same.png": "same",
		"docs/changed.png": "changed", "docs/icon.svg": "svg",
	}
	images := imagesBranch(t, r, staged)
	b := &fakeBucket{
		etags: map[string]string{
			"docs/same.png":    md5Hex("same"),
			"docs/changed.png": md5Hex("before"),
			"docs/live.png":    md5Hex("live"),
		},
		puts: map[string]string{},
	}
	p := publisher{repo: r, bucket: b, images: images, staged: keysOf(staged)}
	got, err := publish(t.Context(), p, base, head)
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
	if !reflect.DeepEqual(b.puts, wantPuts) {
		t.Errorf("uploads = %v, want %v", b.puts, wantPuts)
	}
}

func TestPublish_Errors(t *testing.T) {
	r := newRepo(t)
	base := commit(t, r, nil)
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
			head := commit(t, r, files)
			b := &fakeBucket{etags: tc.etags, puts: map[string]string{}}
			staged := map[string]bool{tc.image: true}
			p := publisher{repo: r, bucket: b, images: head, staged: staged}
			if _, err := publish(t.Context(), p, base, head); err == nil {
				t.Error("publish(): want error")
			}
		})
	}
	t.Run("unknown base", func(t *testing.T) {
		p := publisher{repo: r, bucket: &fakeBucket{}}
		if _, err := publish(t.Context(), p, "missing", "HEAD"); err == nil {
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

func keysOf(files map[string]string) map[string]bool {
	keys := map[string]bool{}
	for key := range files {
		keys[key] = true
	}
	return keys
}

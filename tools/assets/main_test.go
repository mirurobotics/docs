package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun_Usage(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "no command", args: nil},
		{name: "unknown command", args: []string{"upload"}},
		{name: "too few args", args: []string{"publish", "base"}},
		{name: "too many args", args: []string{"preview", "a", "b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			e := env{repo: newRepo(t), getenv: os.Getenv}
			if got := run(t.Context(), e, tc.args, &out); got != 2 {
				t.Errorf("run() = %d, want 2", got)
			}
			if out.String() != usage+"\n" {
				t.Errorf("output = %q, want usage", out.String())
			}
		})
	}
}

func TestRun_Preview(t *testing.T) {
	r := newRepo(t)
	commit(t, r, map[string]string{
		"docs/page.mdx": "![n](https://assets.mirurobotics.com/docs/new.png)",
	})
	images := imagesBranch(t, r, map[string]string{"docs/new.png": "png"})
	var out bytes.Buffer
	e := env{repo: r, getenv: os.Getenv}
	if got := run(t.Context(), e, []string{"preview", images}, &out); got != 0 {
		t.Fatalf("run() = %d, want 0: %s", got, out.String())
	}
	got, err := os.ReadFile(filepath.Join(r.dir, "docs", "page.mdx"))
	if err != nil || string(got) != "![n](/assets/docs/new.png)" {
		t.Errorf("page = %q, %v", got, err)
	}
}

func TestRun_Errors(t *testing.T) {
	r := newRepo(t)
	commit(t, r, nil)
	noEnv := func(string) string { return "" }
	tests := []struct {
		name string
		args []string
	}{
		{name: "check with unknown base", args: []string{"check", "missing"}},
		{name: "preview with unknown ref", args: []string{"preview", "missing"}},
		{name: "publish without R2 settings", args: []string{"publish", "a", "b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			e := env{repo: r, getenv: noEnv}
			if got := run(t.Context(), e, tc.args, &out); got != 2 {
				t.Errorf("run() = %d, want 2", got)
			}
		})
	}
}

func TestRun_Publish(t *testing.T) {
	fake, _ := newFakeR2(t)
	r := newRepo(t)
	base := commit(t, r, nil)
	head := commit(t, r, map[string]string{
		"docs/page.mdx": "![n](https://assets.mirurobotics.com/docs/new.png)\n" +
			"![o](https://assets.mirurobotics.com/docs/missing.png)",
	})
	images := imagesBranch(t, r, map[string]string{"docs/new.png": "png"})
	settings := map[string]string{"R2_ENDPOINT": fake.url, "R2_BUCKET": "bucket"}
	e := env{repo: r, getenv: func(name string) string { return settings[name] }}
	var out bytes.Buffer
	args := []string{"publish", base, head, images}
	if got := run(t.Context(), e, args, &out); got != 1 {
		t.Errorf("run() = %d, want 1", got)
	}
	want := "Published https://assets.mirurobotics.com/docs/new.png\n" +
		"::error::https://assets.mirurobotics.com/docs/missing.png" +
		" is neither published nor on the images branch\n"
	if out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

func TestRun_PublishUnknownImages(t *testing.T) {
	fake, _ := newFakeR2(t)
	r := newRepo(t)
	commit(t, r, nil)
	settings := map[string]string{"R2_ENDPOINT": fake.url, "R2_BUCKET": "bucket"}
	e := env{repo: r, getenv: func(name string) string { return settings[name] }}
	var out bytes.Buffer
	args := []string{"publish", "HEAD", "HEAD", "missing"}
	if got := run(t.Context(), e, args, &out); got != 2 {
		t.Errorf("run() = %d, want 2", got)
	}
}

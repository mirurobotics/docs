package main

import (
	"reflect"
	"testing"
)

func TestAssetKeys(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "none", text: "no images here", want: nil},
		{
			name: "markdown and attribute",
			text: `![a](https://assets.mirurobotics.com/docs/b.png)` + "\n" +
				`<img src="https://assets.mirurobotics.com/docs/a.png" />`,
			want: []string{"docs/a.png", "docs/b.png"},
		},
		{
			name: "duplicates",
			text: "https://assets.mirurobotics.com/docs/a.png " +
				"https://assets.mirurobotics.com/docs/a.png",
			want: []string{"docs/a.png"},
		},
		{
			name: "backtick quoted",
			text: "`https://assets.mirurobotics.com/docs/a.png`",
			want: []string{"docs/a.png"},
		},
		{
			name: "template literal",
			text: "href={`https://assets.mirurobotics.com/docs/api/${version}.yaml`}",
			want: nil,
		},
		{
			name: "outside docs",
			text: "https://assets.mirurobotics.com/other/a.png",
			want: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := assetKeys(tc.text)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("assetKeys() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestContentType(t *testing.T) {
	tests := []struct {
		key    string
		want   string
		wantOK bool
	}{
		{key: "docs/a.png", want: "image/png", wantOK: true},
		{key: "docs/a.JPG", want: "image/jpeg", wantOK: true},
		{key: "docs/a.jpeg", want: "image/jpeg", wantOK: true},
		{key: "docs/a.gif", want: "image/gif", wantOK: true},
		{key: "docs/a.webp", want: "image/webp", wantOK: true},
		{key: "docs/a.svg", want: "image/svg+xml", wantOK: true},
		{key: "docs/a.mp4", want: "video/mp4", wantOK: true},
		{key: "docs/a.txt", want: "", wantOK: false},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			got, ok := contentType(tc.key)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("contentType() = %q, %v, want %q, %v",
					got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestRewriteStaged(t *testing.T) {
	text := `![a](https://assets.mirurobotics.com/docs/new.png)` + "\n" +
		`![b](https://assets.mirurobotics.com/docs/old.png)`
	want := `![a](/assets/docs/new.png)` + "\n" +
		`![b](https://assets.mirurobotics.com/docs/old.png)`
	got := rewriteStaged(text, map[string]bool{"docs/new.png": true})
	if got != want {
		t.Errorf("rewriteStaged() = %q, want %q", got, want)
	}
}

func TestSetOf(t *testing.T) {
	got := setOf([]string{"a", "b", "a"})
	want := map[string]bool{"a": true, "b": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("setOf() = %v, want %v", got, want)
	}
}

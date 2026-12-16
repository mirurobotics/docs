package main

import "testing"

func TestResultFailed(t *testing.T) {
	tests := []struct {
		status status
		want   bool
	}{
		{status: upToDate, want: false},
		{status: uploaded, want: false},
		{status: unsupportedType, want: true},
		{status: alreadyPublished, want: true},
		{status: notStaged, want: true},
		{status: unused, want: true},
	}
	for _, tc := range tests {
		res := result{key: "docs/a.png", status: tc.status}
		if got := res.failed(); got != tc.want {
			t.Errorf("status %d: failed() = %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestResultMessage(t *testing.T) {
	tests := []struct {
		status status
		want   string
	}{
		{
			status: uploaded,
			want:   "Published https://assets.mirurobotics.com/docs/a.png",
		},
		{
			status: unsupportedType,
			want: "docs/a.png: only .gif, .jpeg, .jpg, .mp4, .png, .svg, .webp" +
				" files can be published",
		},
		{
			status: alreadyPublished,
			want: "https://assets.mirurobotics.com/docs/a.png is already published" +
				" and is never overwritten: put the new image on the images branch" +
				" under a new name",
		},
		{
			status: notStaged,
			want: "https://assets.mirurobotics.com/docs/a.png is neither published" +
				" nor on the images branch",
		},
		{
			status: unused,
			want: "https://assets.mirurobotics.com/docs/a.png is on the images" +
				" branch, but no added line uses it",
		},
		{
			status: upToDate,
			want:   "https://assets.mirurobotics.com/docs/a.png is up to date",
		},
	}
	for _, tc := range tests {
		res := result{key: "docs/a.png", status: tc.status}
		if got := res.message(); got != tc.want {
			t.Errorf("status %d: message() = %q, want %q", tc.status, got, tc.want)
		}
	}
}

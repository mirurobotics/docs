package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestR2Find(t *testing.T) {
	fake := newFakeR2(t)
	tests := []struct {
		key     string
		want    object
		wantErr bool
	}{
		{key: "docs/old.png", want: object{exists: true, etag: "abc123"}},
		{key: "docs/new.png"},
		{key: "docs/error.png", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			got, err := fake.store.find(t.Context(), tc.key)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Errorf("find() = %v, %v, want %v, error %v",
					got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestR2PutNew(t *testing.T) {
	fake := newFakeR2(t)
	tests := []struct {
		key      string
		mimeType string
		want     string
	}{
		{key: "docs/new.png", mimeType: "image/png", want: "image/png::new"},
		{
			key:      "docs/new.svg",
			mimeType: "image/svg+xml",
			want:     "image/svg+xml:attachment:new",
		},
	}
	for _, tc := range tests {
		err := fake.store.putNew(t.Context(), tc.key, []byte("new"), tc.mimeType)
		if got := fake.puts[tc.key]; err != nil || got != tc.want {
			t.Errorf("putNew(%s): uploaded %q, %v, want %q", tc.key, got, err, tc.want)
		}
	}
	err := fake.store.putNew(t.Context(), "docs/old.png", []byte("x"), "image/png")
	if err == nil {
		t.Error("putNew() over a published image: want error")
	}
}

func newFakeR2(t *testing.T) *fakeR2 {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	fake := &fakeR2{
		objects: map[assetPath]string{"docs/old.png": "abc123"},
		puts:    map[assetPath]string{},
	}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	fake.url = server.URL
	store, err := newR2(t.Context(), server.URL, "bucket")
	if err != nil {
		t.Fatalf("newR2() error: %v", err)
	}
	fake.store = store
	return fake
}

type fakeR2 struct {
	url     string
	store   r2
	objects map[assetPath]string
	puts    map[assetPath]string
}

func (f *fakeR2) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	key := req.URL.Path[len("/bucket/"):]
	switch {
	case key == "docs/error.png":
		w.WriteHeader(http.StatusForbidden)
	case req.Method == http.MethodHead && f.objects[key] != "":
		w.Header().Set("ETag", `"`+f.objects[key]+`"`)
	case req.Method == http.MethodHead:
		w.WriteHeader(http.StatusNotFound)
	case req.Header.Get("If-None-Match") != "*" || f.objects[key] != "":
		w.WriteHeader(http.StatusPreconditionFailed)
	default:
		body, _ := io.ReadAll(req.Body)
		mimeType := req.Header.Get("Content-Type")
		attachment := req.Header.Get("Content-Disposition")
		f.puts[key] = mimeType + ":" + attachment + ":" + string(body)
	}
}

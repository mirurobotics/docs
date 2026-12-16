package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestR2Etag(t *testing.T) {
	_, store := newFakeR2(t)
	tests := []struct {
		key       string
		want      string
		wantFound bool
		wantErr   bool
	}{
		{key: "docs/old.png", want: "abc123", wantFound: true},
		{key: "docs/new.png", want: "", wantFound: false},
		{key: "docs/error.png", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			got, found, err := store.etag(t.Context(), tc.key)
			failed := (err != nil) != tc.wantErr
			if failed || got != tc.want || found != tc.wantFound {
				t.Errorf("etag() = %q, %v, %v, want %q, %v, error %v",
					got, found, err, tc.want, tc.wantFound, tc.wantErr)
			}
		})
	}
}

func TestR2PutNew(t *testing.T) {
	fake, store := newFakeR2(t)
	err := store.putNew(t.Context(), "docs/new.png", []byte("png"), "image/png")
	if err != nil {
		t.Fatalf("putNew() error: %v", err)
	}
	if got := fake.puts["docs/new.png"]; got != "image/png:png" {
		t.Errorf("uploaded %q, want %q", got, "image/png:png")
	}
	err = store.putNew(t.Context(), "docs/old.png", []byte("x"), "image/png")
	if err == nil {
		t.Error("putNew() over a published image: want error")
	}
}

func newFakeR2(t *testing.T) (*fakeR2, r2) {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	fake := &fakeR2{
		objects: map[string]string{"docs/old.png": "abc123"},
		puts:    map[string]string{},
	}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	fake.url = server.URL
	store, err := newR2(t.Context(), server.URL, "bucket")
	if err != nil {
		t.Fatalf("newR2() error: %v", err)
	}
	return fake, store
}

type fakeR2 struct {
	url     string
	objects map[string]string
	puts    map[string]string
}

func (f *fakeR2) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	key := req.URL.Path[len("/bucket/"):]
	switch {
	case key == "docs/error.png":
		w.WriteHeader(http.StatusInternalServerError)
	case req.Method == http.MethodHead && f.objects[key] != "":
		w.Header().Set("ETag", `"`+f.objects[key]+`"`)
	case req.Method == http.MethodHead:
		w.WriteHeader(http.StatusNotFound)
	case req.Header.Get("If-None-Match") != "*" || f.objects[key] != "":
		w.WriteHeader(http.StatusPreconditionFailed)
	default:
		body, _ := io.ReadAll(req.Body)
		f.puts[key] = req.Header.Get("Content-Type") + ":" + string(body)
	}
}

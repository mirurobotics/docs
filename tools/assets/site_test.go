package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSiteHas(t *testing.T) {
	handler := func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/docs/found.png":
			w.WriteHeader(http.StatusOK)
		case "/docs/error.png":
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()
	lookup := site{client: server.Client(), base: server.URL + "/"}
	tests := []struct {
		key     string
		want    bool
		wantErr bool
	}{
		{key: "docs/found.png", want: true},
		{key: "docs/missing.png", want: false},
		{key: "docs/error.png", wantErr: true},
		{key: "docs/bad\x7f.png", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			got, err := lookup.has(t.Context(), tc.key)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Errorf("has() = %v, %v, want %v, error %v",
					got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestSiteHas_Unreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	lookup := site{client: http.DefaultClient, base: server.URL + "/"}
	if _, err := lookup.has(t.Context(), "docs/a.png"); err == nil {
		t.Error("has() on a closed server: want error")
	}
}

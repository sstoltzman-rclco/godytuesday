package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListContents(t *testing.T) {
	entries := []ContentEntry{
		{Name: "file1.csv", Path: "data/file1.csv", Type: "file", Size: 100},
		{Name: "subdir", Path: "data/subdir", Type: "dir", Size: 0},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("expected Authorization header")
		}
		if r.Header.Get("Accept") != "application/vnd.github.v3+json" {
			t.Error("expected Accept header")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	}))
	defer server.Close()

	ctx := context.Background()
	got, err := ListContents(ctx, server.Client(), "test-token", server.URL+"/test")
	if err != nil {
		t.Fatalf("ListContents() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("got %d entries, want 2", len(got))
	}
	if got[0].Name != "file1.csv" {
		t.Errorf("got[0].Name = %q, want %q", got[0].Name, "file1.csv")
	}
	if got[1].Type != "dir" {
		t.Errorf("got[1].Type = %q, want %q", got[1].Type, "dir")
	}
}

func TestListContents404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	ctx := context.Background()
	_, err := ListContents(ctx, server.Client(), "", server.URL+"/notfound")
	if err == nil {
		t.Error("ListContents() should return error for 404")
	}
}

func TestListContents403(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	ctx := context.Background()
	_, err := ListContents(ctx, server.Client(), "", server.URL+"/ratelimited")
	if err == nil {
		t.Error("ListContents() should return error for 403")
	}
}

func TestFetchRaw(t *testing.T) {
	content := "col1,col2\nval1,val2\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(content))
	}))
	defer server.Close()

	ctx := context.Background()
	got, err := FetchRaw(ctx, server.Client(), "", server.URL+"/file.csv")
	if err != nil {
		t.Fatalf("FetchRaw() error = %v", err)
	}
	if string(got) != content {
		t.Errorf("FetchRaw() = %q, want %q", got, content)
	}
}

func TestFetchRawError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	ctx := context.Background()
	_, err := FetchRaw(ctx, server.Client(), "", server.URL+"/fail")
	if err == nil {
		t.Error("FetchRaw() should return error for 500")
	}
}

func TestGetRateLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rate_limit" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		resp := RateLimitResponse{}
		resp.Resources.Core.Limit = 5000
		resp.Resources.Core.Remaining = 4999
		resp.Resources.Core.Reset = 1700000000
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	ctx := context.Background()
	info, err := GetRateLimit(ctx, server.Client(), "test-token", server.URL)
	if err != nil {
		t.Fatalf("GetRateLimit() error = %v", err)
	}

	if info.Limit != 5000 {
		t.Errorf("Limit = %d, want 5000", info.Limit)
	}
	if info.Remaining != 4999 {
		t.Errorf("Remaining = %d, want 4999", info.Remaining)
	}
}

func TestNewRequest(t *testing.T) {
	ctx := context.Background()

	// With token
	req, err := NewRequest(ctx, http.MethodGet, "https://api.github.com/test", "my-token")
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	if req.Header.Get("Authorization") != "Bearer my-token" {
		t.Error("expected Authorization header with token")
	}

	// Without token
	req, err = NewRequest(ctx, http.MethodGet, "https://api.github.com/test", "")
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	if req.Header.Get("Authorization") != "" {
		t.Error("expected no Authorization header without token")
	}
}

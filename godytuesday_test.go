package godytuesday

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	gh "github.com/sstoltzman-rclco/godytuesday/internal/github"
)

// mockGitHubServer creates a test server that simulates GitHub API responses.
func mockGitHubServer(t *testing.T) (*httptest.Server, *Client) {
	t.Helper()

	mux := http.NewServeMux()

	// GET /repos/rfordatascience/tidytuesday/contents/data
	mux.HandleFunc("/repos/rfordatascience/tidytuesday/contents/data", func(w http.ResponseWriter, r *http.Request) {
		entries := []gh.ContentEntry{
			{Name: "2024", Path: "data/2024", Type: "dir"},
			{Name: "2023", Path: "data/2023", Type: "dir"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	})

	// GET /repos/rfordatascience/tidytuesday/contents/data/2024
	mux.HandleFunc("/repos/rfordatascience/tidytuesday/contents/data/2024", func(w http.ResponseWriter, r *http.Request) {
		entries := []gh.ContentEntry{
			{Name: "2024-01-16", Path: "data/2024/2024-01-16", Type: "dir"},
			{Name: "2024-01-23", Path: "data/2024/2024-01-23", Type: "dir"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	})

	// GET /repos/rfordatascience/tidytuesday/contents/data/2024/2024-01-16
	mux.HandleFunc("/repos/rfordatascience/tidytuesday/contents/data/2024/2024-01-16", func(w http.ResponseWriter, r *http.Request) {
		entries := []gh.ContentEntry{
			{Name: "readme.md", Path: "data/2024/2024-01-16/readme.md", Type: "file", DownloadURL: ""},
			{Name: "polling_places.csv", Path: "data/2024/2024-01-16/polling_places.csv", Type: "file", DownloadURL: ""},
			{Name: "metadata.json", Path: "data/2024/2024-01-16/metadata.json", Type: "file", DownloadURL: ""},
			{Name: "01_words_means.png", Path: "data/2024/2024-01-16/01_words_means.png", Type: "file", DownloadURL: ""},
			{Name: "chart.jpg", Path: "data/2024/2024-01-16/chart.jpg", Type: "file", DownloadURL: ""},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	})

	// GET /rate_limit
	mux.HandleFunc("/rate_limit", func(w http.ResponseWriter, r *http.Request) {
		resp := gh.RateLimitResponse{}
		resp.Resources.Core.Limit = 60
		resp.Resources.Core.Remaining = 58
		resp.Resources.Core.Reset = 1700000000
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(mux)

	client := &Client{
		httpClient: server.Client(),
		token:      "test-token",
		baseURL:    server.URL,
	}

	return server, client
}

// mockRawServer creates a test server that serves raw file content.
func mockRawServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/rfordatascience/tidytuesday/main/data/2024/2024-01-16/polling_places.csv", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("state,county,name\nCA,Los Angeles,City Hall\nNY,Manhattan,PS 41\n"))
	})

	mux.HandleFunc("/rfordatascience/tidytuesday/main/data/2024/2024-01-16/metadata.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"key":"source","value":"data.gov"},{"key":"topic","value":"elections"}]`))
	})

	mux.HandleFunc("/rfordatascience/tidytuesday/main/data/2024/2024-01-16/readme.md", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("# Polling Places\n\nData about US polling places.\n"))
	})

	return httptest.NewServer(mux)
}

func TestDatasetsWithMock(t *testing.T) {
	server, client := mockGitHubServer(t)
	defer server.Close()

	ctx := context.Background()
	datasets, err := fetchDatasets(ctx, client, 2024)
	if err != nil {
		t.Fatalf("fetchDatasets() error = %v", err)
	}

	if len(datasets) != 2 {
		t.Fatalf("got %d datasets, want 2", len(datasets))
	}
	if datasets[0].Date != "2024-01-16" {
		t.Errorf("datasets[0].Date = %q, want %q", datasets[0].Date, "2024-01-16")
	}
}

func TestFetchAvailableYears(t *testing.T) {
	server, client := mockGitHubServer(t)
	defer server.Close()

	ctx := context.Background()
	years, err := fetchAvailableYears(ctx, client)
	if err != nil {
		t.Fatalf("fetchAvailableYears() error = %v", err)
	}

	if len(years) != 2 {
		t.Fatalf("got %d years, want 2", len(years))
	}
}

func TestListDatasetFiles(t *testing.T) {
	server, client := mockGitHubServer(t)
	defer server.Close()

	ctx := context.Background()
	files, err := listDatasetFiles(ctx, client, "2024-01-16")
	if err != nil {
		t.Fatalf("listDatasetFiles() error = %v", err)
	}

	// Should exclude readme.md
	if len(files) != 2 {
		t.Fatalf("got %d files, want 2 (readme excluded)", len(files))
	}

	for _, f := range files {
		if f == "readme.md" {
			t.Error("listDatasetFiles() should exclude readme.md")
		}
	}
}

func TestCheckRateLimitWithMock(t *testing.T) {
	server, client := mockGitHubServer(t)
	defer server.Close()

	ctx := context.Background()
	info, err := client.getRateLimit(ctx)
	if err != nil {
		t.Fatalf("getRateLimit() error = %v", err)
	}

	if info.Limit != 60 {
		t.Errorf("Limit = %d, want 60", info.Limit)
	}
	if info.Remaining != 58 {
		t.Errorf("Remaining = %d, want 58", info.Remaining)
	}
}

func TestDownloadAndParseWithMock(t *testing.T) {
	apiServer, client := mockGitHubServer(t)
	defer apiServer.Close()

	rawServer := mockRawServer(t)
	defer rawServer.Close()

	// Override the raw base URL by changing contentsURL behavior
	// We need to test with the raw server, so we'll test downloadFile directly
	ctx := context.Background()
	cfg := &config{useCache: false}

	// Temporarily use the test raw server by fetching directly
	data, err := client.fetchRaw(ctx, rawServer.URL+"/rfordatascience/tidytuesday/main/data/2024/2024-01-16/polling_places.csv")
	if err != nil {
		t.Fatalf("fetchRaw() error = %v", err)
	}

	df, err := parseDataFrame("polling_places.csv", data)
	if err != nil {
		t.Fatalf("parseDataFrame() error = %v", err)
	}

	if df.Nrow() != 2 {
		t.Errorf("rows = %d, want 2", df.Nrow())
	}
	if df.Ncol() != 3 {
		t.Errorf("cols = %d, want 3", df.Ncol())
	}
	_ = cfg
}

func TestDownloadAndParseJSON(t *testing.T) {
	rawServer := mockRawServer(t)
	defer rawServer.Close()

	server, client := mockGitHubServer(t)
	defer server.Close()

	ctx := context.Background()
	data, err := client.fetchRaw(ctx, rawServer.URL+"/rfordatascience/tidytuesday/main/data/2024/2024-01-16/metadata.json")
	if err != nil {
		t.Fatalf("fetchRaw() error = %v", err)
	}

	df, err := parseDataFrame("metadata.json", data)
	if err != nil {
		t.Fatalf("parseDataFrame(json) error = %v", err)
	}

	if df.Nrow() != 2 {
		t.Errorf("rows = %d, want 2", df.Nrow())
	}
}

func TestLoadValidatesDate(t *testing.T) {
	ctx := context.Background()

	_, err := Load(ctx, "2024-01-15") // Monday
	if err == nil {
		t.Error("Load() should reject non-Tuesday dates")
	}

	_, err = Load(ctx, "invalid")
	if err == nil {
		t.Error("Load() should reject invalid date format")
	}
}

func TestDownloadValidatesDate(t *testing.T) {
	ctx := context.Background()

	_, err := Download(ctx, "2024-01-15")
	if err == nil {
		t.Error("Download() should reject non-Tuesday dates")
	}
}

func TestReadmeValidatesDate(t *testing.T) {
	ctx := context.Background()

	_, err := Readme(ctx, "2024-01-15")
	if err == nil {
		t.Error("Readme() should reject non-Tuesday dates")
	}
}

func TestDownloadFileValidatesDate(t *testing.T) {
	ctx := context.Background()

	_, err := DownloadFile(ctx, "not-a-date", "file.csv")
	if err == nil {
		t.Error("DownloadFile() should reject invalid dates")
	}
}

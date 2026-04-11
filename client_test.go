package godytuesday

import (
	"os"
	"testing"
)

func TestNewClientWithToken(t *testing.T) {
	client := NewClient("my-token")
	if client.token != "my-token" {
		t.Errorf("token = %q, want %q", client.token, "my-token")
	}
	if client.baseURL != githubAPIBase {
		t.Errorf("baseURL = %q, want %q", client.baseURL, githubAPIBase)
	}
	if client.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
}

func TestNewClientFromEnv(t *testing.T) {
	os.Setenv("GITHUB_TOKEN", "env-token")
	defer os.Unsetenv("GITHUB_TOKEN")

	client := NewClient("")
	if client.token != "env-token" {
		t.Errorf("token = %q, want %q from env", client.token, "env-token")
	}
}

func TestNewClientNoToken(t *testing.T) {
	os.Unsetenv("GITHUB_TOKEN")

	client := NewClient("")
	if client.token != "" {
		t.Errorf("token = %q, want empty", client.token)
	}
}

func TestDefaultClient(t *testing.T) {
	cfg := &config{token: "cfg-token"}
	client := defaultClient(cfg)
	if client.token != "cfg-token" {
		t.Errorf("token = %q, want %q", client.token, "cfg-token")
	}
}

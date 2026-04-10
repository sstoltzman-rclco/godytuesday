package godytuesday

import (
	"errors"
	"net/http"
	"os"
	"time"
)

var errNotImplemented = errors.New("not implemented")

const (
	// githubAPIBase is the base URL for the GitHub API.
	githubAPIBase = "https://api.github.com"

	// tidyTuesdayRepo is the owner/repo for the TidyTuesday data repository.
	tidyTuesdayRepo = "rfordatascience/tidytuesday"

	// defaultTimeout is the HTTP client timeout.
	defaultTimeout = 30 * time.Second
)

// Client handles HTTP communication with the GitHub API.
type Client struct {
	httpClient *http.Client
	token      string
	baseURL    string
}

// NewClient creates a new GitHub API client.
// If token is empty, it reads from the GITHUB_TOKEN environment variable.
func NewClient(token string) *Client {
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	return &Client{
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		token:   token,
		baseURL: githubAPIBase,
	}
}

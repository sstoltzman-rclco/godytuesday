package godytuesday

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	gh "github.com/sstoltzman-rclco/godytuesday/internal/github"
)

var errNotImplemented = errors.New("not implemented")

const (
	// githubAPIBase is the base URL for the GitHub API.
	githubAPIBase = "https://api.github.com"

	// githubRawBase is the base URL for raw GitHub content.
	githubRawBase = "https://raw.githubusercontent.com"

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

// listContents fetches directory contents from the GitHub Contents API.
func (c *Client) listContents(ctx context.Context, url string) ([]gh.ContentEntry, error) {
	return gh.ListContents(ctx, c.httpClient, c.token, url)
}

// fetchRaw downloads raw file content from a URL.
func (c *Client) fetchRaw(ctx context.Context, url string) ([]byte, error) {
	return gh.FetchRaw(ctx, c.httpClient, c.token, url)
}

// getRateLimit fetches the current GitHub API rate limit.
func (c *Client) getRateLimit(ctx context.Context) (*gh.RateLimitInfo, error) {
	return gh.GetRateLimit(ctx, c.httpClient, c.token, c.baseURL)
}

// defaultClient returns a Client using the config's token or the default.
func defaultClient(cfg *config) *Client {
	return NewClient(cfg.token)
}

// Package godytuesday provides access to TidyTuesday datasets.
//
// It combines the best features from R's tidytuesdayR, Python's pydytuesday,
// and Julia's TidierTuesday.jl into a Go-idiomatic library.
package godytuesday

import (
	"context"
	"time"

	"github.com/go-gota/gota/dataframe"
)

// Dataset represents metadata for a TidyTuesday dataset.
type Dataset struct {
	Date  string // Date in YYYY-MM-DD format (always a Tuesday)
	Title string // Human-readable dataset title
	URL   string // GitHub URL to the dataset directory
}

// RateLimit represents the current GitHub API rate limit status.
type RateLimit struct {
	Remaining int       // Number of requests remaining
	Limit     int       // Total requests allowed per window
	ResetAt   time.Time // When the rate limit window resets
}

// Option configures optional behavior for API calls.
type Option func(*config)

type config struct {
	token    string
	cacheDir string
	files    []string
	useCache bool
}

// WithToken sets the GitHub API token for authentication.
func WithToken(token string) Option {
	return func(c *config) {
		c.token = token
	}
}

// WithCache enables or disables local caching.
func WithCache(enabled bool) Option {
	return func(c *config) {
		c.useCache = enabled
	}
}

// WithFiles limits the download to specific filenames.
func WithFiles(files ...string) Option {
	return func(c *config) {
		c.files = files
	}
}

// WithCacheDir overrides the default cache directory for this call.
func WithCacheDir(dir string) Option {
	return func(c *config) {
		c.cacheDir = dir
	}
}

func applyOptions(opts []Option) *config {
	cfg := &config{
		useCache: true,
		cacheDir: GetCacheDir(),
	}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// Load fetches all datasets for the given date and returns them as a map
// of DataFrames keyed by filename (without extension).
func Load(ctx context.Context, date string, opts ...Option) (map[string]*dataframe.DataFrame, error) {
	// TODO: implement
	_ = applyOptions(opts)
	_ = ctx
	_ = date
	return nil, errNotImplemented
}

// LoadByWeek fetches datasets by year and ISO week number.
func LoadByWeek(ctx context.Context, year, week int, opts ...Option) (map[string]*dataframe.DataFrame, error) {
	// TODO: implement
	_ = applyOptions(opts)
	_ = ctx
	_ = year
	_ = week
	return nil, errNotImplemented
}

// Available returns all available datasets grouped by year.
func Available(ctx context.Context) (map[int][]Dataset, error) {
	// TODO: implement
	_ = ctx
	return nil, errNotImplemented
}

// Datasets returns available datasets for a specific year.
func Datasets(ctx context.Context, year int) ([]Dataset, error) {
	// TODO: implement
	_ = ctx
	_ = year
	return nil, errNotImplemented
}

// DownloadFile downloads a single file from a dataset and returns it as a DataFrame.
func DownloadFile(ctx context.Context, date, filename string, opts ...Option) (*dataframe.DataFrame, error) {
	// TODO: implement
	_ = applyOptions(opts)
	_ = ctx
	_ = date
	_ = filename
	return nil, errNotImplemented
}

// Download downloads all files for a dataset date.
func Download(ctx context.Context, date string, opts ...Option) (map[string]*dataframe.DataFrame, error) {
	// TODO: implement
	_ = applyOptions(opts)
	_ = ctx
	_ = date
	return nil, errNotImplemented
}

// Readme fetches the readme content for a dataset date.
func Readme(ctx context.Context, date string) (string, error) {
	// TODO: implement
	_ = ctx
	_ = date
	return "", errNotImplemented
}

// CheckRateLimit returns the current GitHub API rate limit status.
func CheckRateLimit(ctx context.Context) (*RateLimit, error) {
	// TODO: implement
	_ = ctx
	return nil, errNotImplemented
}

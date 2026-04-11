// Package godytuesday provides access to TidyTuesday datasets.
//
// It combines the best features from R's tidytuesdayR, Python's pydytuesday,
// and Julia's TidierTuesday.jl into a Go-idiomatic library.
package godytuesday

import (
	"context"
	"fmt"
	"strings"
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
	if err := validateDate(date); err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	cfg := applyOptions(opts)
	client := defaultClient(cfg)
	return downloadAllFiles(ctx, client, cfg, date)
}

// LoadByWeek fetches datasets by year and ISO week number.
func LoadByWeek(ctx context.Context, year, week int, opts ...Option) (map[string]*dataframe.DataFrame, error) {
	date, err := dateFromYearWeek(year, week)
	if err != nil {
		return nil, fmt.Errorf("load by week: %w", err)
	}
	cfg := applyOptions(opts)
	client := defaultClient(cfg)
	return downloadAllFiles(ctx, client, cfg, date)
}

// Available returns all available datasets grouped by year.
func Available(ctx context.Context, opts ...Option) (map[int][]Dataset, error) {
	cfg := applyOptions(opts)
	client := defaultClient(cfg)

	years, err := fetchAvailableYears(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("available: %w", err)
	}

	result := make(map[int][]Dataset, len(years))
	for _, y := range years {
		datasets, err := fetchDatasets(ctx, client, y)
		if err != nil {
			return nil, fmt.Errorf("available year %d: %w", y, err)
		}
		result[y] = datasets
	}
	return result, nil
}

// Datasets returns available datasets for a specific year.
func Datasets(ctx context.Context, year int, opts ...Option) ([]Dataset, error) {
	cfg := applyOptions(opts)
	client := defaultClient(cfg)
	datasets, err := fetchDatasets(ctx, client, year)
	if err != nil {
		return nil, fmt.Errorf("datasets: %w", err)
	}
	return datasets, nil
}

// DownloadFile downloads a single file from a dataset and returns it as a DataFrame.
func DownloadFile(ctx context.Context, date, filename string, opts ...Option) (*dataframe.DataFrame, error) {
	if err := validateDate(date); err != nil {
		return nil, fmt.Errorf("download file: %w", err)
	}
	cfg := applyOptions(opts)
	client := defaultClient(cfg)
	return downloadAndParse(ctx, client, cfg, date, filename)
}

// Download downloads all files for a dataset date.
func Download(ctx context.Context, date string, opts ...Option) (map[string]*dataframe.DataFrame, error) {
	if err := validateDate(date); err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	cfg := applyOptions(opts)
	client := defaultClient(cfg)
	return downloadAllFiles(ctx, client, cfg, date)
}

// Readme fetches the readme content for a dataset date.
func Readme(ctx context.Context, date string, opts ...Option) (string, error) {
	if err := validateDate(date); err != nil {
		return "", fmt.Errorf("readme: %w", err)
	}
	cfg := applyOptions(opts)
	client := defaultClient(cfg)

	// Try readme.md first, then README.md
	for _, name := range []string{"readme.md", "README.md"} {
		data, err := downloadFile(ctx, client, cfg, date, name)
		if err != nil {
			if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not found") {
				continue
			}
			return "", fmt.Errorf("fetching readme: %w", err)
		}
		return string(data), nil
	}
	return "", fmt.Errorf("no readme found for %s", date)
}

// CheckRateLimit returns the current GitHub API rate limit status.
func CheckRateLimit(ctx context.Context, opts ...Option) (*RateLimit, error) {
	cfg := applyOptions(opts)
	client := defaultClient(cfg)

	info, err := client.getRateLimit(ctx)
	if err != nil {
		return nil, fmt.Errorf("check rate limit: %w", err)
	}

	return &RateLimit{
		Remaining: info.Remaining,
		Limit:     info.Limit,
		ResetAt:   info.ResetAt,
	}, nil
}

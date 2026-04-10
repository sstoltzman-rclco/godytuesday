# godytuesday

A Go library and CLI for accessing TidyTuesday datasets — the best features from R's `tidytuesdayR`, Python's `pydytuesday`, and Julia's `TidierTuesday.jl`.

## Build & Test

```bash
go build ./...          # Build all packages
go test ./...           # Run all tests
go test -v ./...        # Verbose test output
go test -race ./...     # Test with race detector
go vet ./...            # Static analysis
golangci-lint run       # Lint (if installed)
```

## Architecture

```
godytuesday.go          # Public API: Load, Available, Datasets, etc.
client.go               # GitHub API HTTP client with rate limiting
cache.go                # Local file cache (~/.godytuesday/cache/)
datasets.go             # Dataset discovery & metadata parsing
download.go             # File download logic (CSV, TSV, JSON, etc.)
dates.go                # Tuesday date utilities
cmd/godytuesday/        # CLI binary
internal/github/        # Internal GitHub API helpers
testdata/               # Test fixtures (mock responses, sample data)
```

## Key Types

- `Dataset` — metadata for a TidyTuesday dataset (date, title, URL)
- `RateLimit` — GitHub API rate limit status
- `Option` — functional options: `WithCache`, `WithToken`, `WithFiles`
- Returns `map[string]*dataframe.DataFrame` for multi-file datasets

## Reference Repos

1. **R** (tidytuesdayR): `tt_load()`, `tt_available()`, `tt_download()`, `readme()`
2. **Python** (pydytuesday): 9 functions — discovery, download, CLI, rate limiting
3. **Julia** (TidierTuesday.jl): 8 functions — local caching, named tuple returns

Data repo: https://github.com/rfordatascience/tidytuesday
- Data lives at `/data/YYYY/YYYY-MM-DD/*.csv` with `readme.md` per dataset

## Go Conventions

- `context.Context` as first param for all network calls
- `error` as last return value
- Functional options pattern (`Option func(*config)`)
- Table-driven tests
- No panics in library code — always return errors

## Critical Rules

- **NEVER** download or read CSV data files from the TidyTuesday `data/` folder during development
- Use `testdata/` fixtures for testing, not live data
- GitHub token via `GITHUB_TOKEN` env var or `WithToken()` option
- Default cache directory: `~/.godytuesday/cache/`

## DataFrame Library

Using `github.com/go-gota/gota/dataframe` — the most mature Go dataframe library.

## Target API Surface

```go
// Core loading
Load(date string, opts ...Option) (map[string]*dataframe.DataFrame, error)
LoadByWeek(year, week int, opts ...Option) (map[string]*dataframe.DataFrame, error)

// Discovery
Available() (map[int][]Dataset, error)
Datasets(year int) ([]Dataset, error)

// Download
DownloadFile(date, filename string, opts ...Option) (*dataframe.DataFrame, error)
Download(date string, opts ...Option) (map[string]*dataframe.DataFrame, error)

// Utilities
LastTuesday(from ...time.Time) time.Time
Readme(date string) (string, error)
CheckRateLimit() (*RateLimit, error)

// Cache
SetCacheDir(path string)
GetCacheDir() string
ClearCache() error
```

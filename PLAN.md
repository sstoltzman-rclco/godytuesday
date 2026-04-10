# Plan: Set Up godytuesday Project Infrastructure

## Context

The user wants to create **godytuesday** — a Go library (+ CLI) that recreates the best features from three TidyTuesday ecosystem libraries:
- **R**: `tidytuesdayR` — `tt_load()`, `tt_available()`, `tt_download()`, `readme()`
- **Python**: `pydytuesday` — 9 functions including discovery, download, CLI, rate limiting
- **Julia**: `TidierTuesday.jl` — 8 functions including local caching, named tuple returns

**Key decisions made:**
- DataFrame library: **gota/dataframe** (most mature Go dataframe lib)
- CLI: **Yes** — both importable package + `godytuesday` CLI binary
- Agent team: **Full team (5-7 agents)** for maximum parallelism

## Reference Repos (DO NOT read CSV data files)

1. https://github.com/rfordatascience/tidytuesday (R — original data repo + companion tidytuesdayR package)
2. https://github.com/posit-dev/pydytuesday (Python port)
3. https://github.com/TidierOrg/TidierTuesday.jl (Julia port)

---

## Step 1: Initialize Go Module & Project Structure

Create the directory skeleton and initialize the Go module:

```
godytuesday/
├── go.mod                          # module github.com/sstoltzman-rclco/godytuesday
├── CLAUDE.md                       # Project context for all agents
├── .gitignore
├── .claude/
│   ├── settings.json               # Agent team config, permissions
│   ├── agents/                     # 6 specialized agents
│   │   ├── architect.md
│   │   ├── go-developer.md
│   │   ├── api-researcher.md
│   │   ├── test-writer.md
│   │   ├── cli-developer.md
│   │   └── code-reviewer.md
│   └── rules/
│       ├── go-conventions.md
│       └── api-design.md
├── godytuesday.go                  # Main package: public API
├── client.go                       # GitHub API client
├── cache.go                        # Local caching (from Julia)
├── datasets.go                     # Dataset discovery & metadata
├── download.go                     # File download logic
├── dates.go                        # Tuesday date utilities
├── cmd/
│   └── godytuesday/
│       └── main.go                 # CLI entry point
├── internal/
│   └── github/
│       └── api.go                  # Internal GitHub API helpers
└── testdata/                       # Test fixtures (not real data)
```

## Step 2: Create CLAUDE.md

Project-level instructions covering:
- Build commands (`go build ./...`, `go test ./...`)
- Architecture overview (package layout, key types)
- The three reference repos and what to take from each
- Go conventions (error handling, context.Context, naming)
- **Critical rule**: Never download/read CSV data files from the TidyTuesday data/ folder
- Target API surface (see Step 4)

## Step 3: Create 6 Agent Definitions

### Agent 1: `architect` (Opus)
- **Role**: Design API surface, package structure, type definitions
- **Tools**: Read, Grep, Glob, WebFetch, WebSearch
- **Focus**: Ensures Go-idiomatic API design, reviews type decisions, resolves design questions
- **Model**: opus (needs deep reasoning)

### Agent 2: `go-developer` (Sonnet)
- **Role**: Primary implementation agent — writes Go code
- **Tools**: All (Read, Edit, Write, Bash, Grep, Glob)
- **Focus**: Implements the core library functions, handles GitHub API integration
- **Model**: sonnet (fast, good at code generation)
- **Isolation**: worktree (safe parallel development)

### Agent 3: `api-researcher` (Sonnet)
- **Role**: Researches the R/Python/Julia repos for implementation details
- **Tools**: Read, Grep, Glob, WebFetch, WebSearch (read-only)
- **Focus**: Examines source repos, extracts API patterns, data formats, edge cases
- **DisallowedTools**: Edit, Write (read-only agent)

### Agent 4: `test-writer` (Sonnet)
- **Role**: Writes comprehensive tests for all public functions
- **Tools**: Read, Edit, Write, Bash, Grep, Glob
- **Focus**: Table-driven tests, mock HTTP responses, integration test scaffolding
- **Isolation**: worktree

### Agent 5: `cli-developer` (Sonnet)
- **Role**: Builds the CLI binary using cobra or stdlib flags
- **Tools**: All
- **Focus**: `cmd/godytuesday/` — subcommands mirroring the public API
- **Isolation**: worktree

### Agent 6: `code-reviewer` (Opus)
- **Role**: Reviews PRs and code for quality, idioms, security
- **Tools**: Read, Grep, Glob (read-only)
- **DisallowedTools**: Edit, Write, Bash
- **Focus**: Go idioms, error handling, API consistency, no secrets in code

## Step 4: Define Target Go API

Based on the best features across all three libraries:

```go
package godytuesday

// Core loading
func Load(date string, opts ...Option) (map[string]*dataframe.DataFrame, error)
func LoadByWeek(year, week int, opts ...Option) (map[string]*dataframe.DataFrame, error)

// Dataset discovery
func Available() (map[int][]Dataset, error)
func Datasets(year int) ([]Dataset, error)

// Individual file operations
func DownloadFile(date, filename string, opts ...Option) (*dataframe.DataFrame, error)
func Download(date string, opts ...Option) (map[string]*dataframe.DataFrame, error)

// Utilities
func LastTuesday(from ...time.Time) time.Time
func Readme(date string) (string, error)
func CheckRateLimit() (*RateLimit, error)

// Cache management (from Julia)
func SetCacheDir(path string)
func GetCacheDir() string
func ClearCache() error

// Types
type Dataset struct { Date, Title, URL string }
type RateLimit struct { Remaining, Limit int; ResetAt time.Time }
type Option func(*config)  // WithCache, WithToken, WithFiles, etc.
```

## Step 5: Create Rules Files

### `.claude/rules/go-conventions.md`
- Always use `context.Context` as first param for network calls
- Return `error` as last return value
- Use functional options pattern for optional config
- Table-driven tests
- `golangci-lint` for linting

### `.claude/rules/api-design.md`
- Mirror the naming conventions from the reference libraries where idiomatic
- Use `gota/dataframe.DataFrame` for tabular data
- Support both date string and year/week addressing
- Local cache in `~/.godytuesday/cache/` by default
- GitHub token via `GITHUB_TOKEN` env var or Option

## Step 6: Create settings.json

```json
{
  "permissions": {
    "allow": [
      "Bash(go build:*)",
      "Bash(go test:*)",
      "Bash(go mod:*)",
      "Bash(go vet:*)",
      "Bash(golangci-lint:*)"
    ]
  }
}
```

## Step 7: Save Project Memory

Create memory entries for:
- **user**: User is building a Go TidyTuesday library, prefers full agent teams
- **project**: godytuesday project goals, reference repos, key decisions (gota, CLI, full team)
- **reference**: Links to the 3 source repos and their key API surfaces

## Step 8: Initialize Git Repository

- Already done: `git init`, branch renamed to `main`, pushed to `github.com/sstoltzman-rclco/godytuesday`
- After scaffolding: commit all infrastructure files

---

## Verification

After setup is complete, verify by:
1. `go build ./...` compiles (even if functions are stubs)
2. `go test ./...` runs (even if no tests yet)
3. All 6 agent files exist in `.claude/agents/`
4. `CLAUDE.md` loads correctly
5. Memory files are properly indexed
6. Invoking `@architect` or `@go-developer` works in Claude Code

---

## Research Summary: Three Source Libraries

### R (tidytuesdayR)
- Not a package itself — data repo at rfordatascience/tidytuesday
- Companion R package `tidytuesdayR` provides: `tt_load(date_or_year, week, files, auth)`, `tt_available()`, `tt_download()`, `readme()`, `use_tidytemplate()`
- Data organized as `/data/YYYY/YYYY-MM-DD/*.csv` with readme.md per dataset
- Returns `tt_data` object with `$` notation access

### Python (pydytuesday)
- 9 exported functions: `last_tuesday()`, `tt_available()`, `tt_datasets(year)`, `tt_download_file()`, `tt_download()`, `readme()`, `rate_limit_check()`, `get_date()`, `get_week()`
- Single class `TidyTuesdayPy` with module-level wrappers
- CLI interface via entry point
- Supports CSV, TSV, Excel, JSON, Parquet via pandas
- No caching — fresh GitHub API queries each time
- Dependencies: beautifulsoup4, markdown, pandas, pytz, requests

### Julia (TidierTuesday.jl)
- 8 exported functions: `tt_load()`, `get_last_tuesday()`, `list_datasets()`, `download_file()`, `download_dataset()`, `show_readme()`, `check_rate_limit()`, `set_cache_dir()`/`get_cache_dir()`
- Local caching in `~/.tidytuesday/cache/` (configurable)
- Returns NamedTuple of DataFrames
- Modular: dates.jl, api.jl, download.jl, load.jl
- Dependencies: HTTP, JSON3, DataFrames, CSV

---
description: API design rules for the godytuesday library
globs: "*.go"
---

# API Design Rules

- Use `gota/dataframe.DataFrame` for all tabular data returns
- Support both date string ("2024-01-16") and year/week addressing for dataset lookup
- Local cache directory defaults to `~/.godytuesday/cache/` (configurable via `SetCacheDir`)
- GitHub token sourced from `GITHUB_TOKEN` env var or `WithToken()` option
- Multi-file datasets return `map[string]*dataframe.DataFrame` keyed by filename (without extension)
- Mirror naming from reference libraries where Go-idiomatic (e.g., `Load` not `tt_load`)
- All public functions that hit the network should accept `Option` variadic args
- Dataset dates must be Tuesdays — validate and return clear errors
- Support CSV, TSV, and JSON file formats at minimum

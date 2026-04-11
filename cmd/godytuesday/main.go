// Command godytuesday is a CLI for accessing TidyTuesday datasets.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/go-gota/gota/dataframe"
	"github.com/sstoltzman-rclco/godytuesday"
)

const usage = `godytuesday - Access TidyTuesday datasets from the command line

Usage:
  godytuesday <command> [arguments]

Commands:
  load <date>              Load all datasets for a date (YYYY-MM-DD)
  list [--year YYYY]       List available datasets
  download <date> [file]   Download dataset files
  readme <date>            Show dataset readme
  cache clear              Clear local cache
  cache dir                Show cache directory
  ratelimit                Check GitHub API rate limit
  last-tuesday             Show the most recent Tuesday

Flags:
  --json                   Output in JSON format
  --help, -h               Show this help

Environment:
  GITHUB_TOKEN             GitHub API token for authentication
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]
	jsonOutput := removeFlag(&args, "--json")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var err error
	switch cmd {
	case "--help", "-h", "help":
		fmt.Print(usage)
		return
	case "load":
		err = cmdLoad(ctx, args, jsonOutput)
	case "list":
		err = cmdList(ctx, args, jsonOutput)
	case "download":
		err = cmdDownload(ctx, args, jsonOutput)
	case "readme":
		err = cmdReadme(ctx, args)
	case "cache":
		err = cmdCache(args)
	case "ratelimit":
		err = cmdRateLimit(ctx, jsonOutput)
	case "last-tuesday":
		fmt.Println(godytuesday.LastTuesday().Format("2006-01-02"))
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func cmdLoad(ctx context.Context, args []string, jsonOut bool) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: godytuesday load <date>")
	}
	date := args[0]

	dfs, err := godytuesday.Load(ctx, date)
	if err != nil {
		return err
	}

	if jsonOut {
		return printDataFramesJSON(dfs)
	}
	return printDataFramesTable(dfs)
}

func cmdList(ctx context.Context, args []string, jsonOut bool) error {
	var year int
	for i, arg := range args {
		if arg == "--year" && i+1 < len(args) {
			var err error
			year, err = strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("invalid year: %s", args[i+1])
			}
		}
	}

	if year > 0 {
		datasets, err := godytuesday.Datasets(ctx, year)
		if err != nil {
			return err
		}
		if jsonOut {
			return printJSON(datasets)
		}
		fmt.Printf("Datasets for %d:\n\n", year)
		for _, d := range datasets {
			fmt.Printf("  %s  %s\n", d.Date, d.URL)
		}
		return nil
	}

	available, err := godytuesday.Available(ctx)
	if err != nil {
		return err
	}
	if jsonOut {
		return printJSON(available)
	}

	var years []int
	for y := range available {
		years = append(years, y)
	}
	sort.Ints(years)

	for _, y := range years {
		fmt.Printf("%d: %d datasets\n", y, len(available[y]))
	}
	return nil
}

func cmdDownload(ctx context.Context, args []string, jsonOut bool) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: godytuesday download <date> [file]")
	}
	date := args[0]

	if len(args) >= 2 {
		filename := args[1]
		df, err := godytuesday.DownloadFile(ctx, date, filename)
		if err != nil {
			return err
		}
		if jsonOut {
			return printDataFramesJSON(map[string]*dataframe.DataFrame{filename: df})
		}
		fmt.Printf("=== %s ===\n", filename)
		fmt.Println(df)
		return nil
	}

	dfs, err := godytuesday.Download(ctx, date)
	if err != nil {
		return err
	}
	if jsonOut {
		return printDataFramesJSON(dfs)
	}
	return printDataFramesTable(dfs)
}

func cmdReadme(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: godytuesday readme <date>")
	}
	content, err := godytuesday.Readme(ctx, args[0])
	if err != nil {
		return err
	}
	fmt.Println(content)
	return nil
}

func cmdCache(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: godytuesday cache <clear|dir>")
	}
	switch args[0] {
	case "clear":
		if err := godytuesday.ClearCache(); err != nil {
			return err
		}
		fmt.Println("Cache cleared.")
		return nil
	case "dir":
		fmt.Println(godytuesday.GetCacheDir())
		return nil
	default:
		return fmt.Errorf("unknown cache subcommand: %s", args[0])
	}
}

func cmdRateLimit(ctx context.Context, jsonOut bool) error {
	rl, err := godytuesday.CheckRateLimit(ctx)
	if err != nil {
		return err
	}
	if jsonOut {
		return printJSON(rl)
	}
	fmt.Printf("Rate Limit: %d / %d remaining\n", rl.Remaining, rl.Limit)
	fmt.Printf("Resets at:  %s\n", rl.ResetAt.Local().Format(time.RFC3339))
	return nil
}

// removeFlag removes a flag from args and returns true if it was present.
func removeFlag(args *[]string, flag string) bool {
	for i, a := range *args {
		if a == flag {
			*args = append((*args)[:i], (*args)[i+1:]...)
			return true
		}
	}
	return false
}

func printJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func printDataFramesJSON(dfs map[string]*dataframe.DataFrame) error {
	// Convert DataFrames to maps for JSON serialization
	result := make(map[string]interface{}, len(dfs))
	for name, df := range dfs {
		records := df.Maps()
		result[name] = records
	}
	return printJSON(result)
}

func printDataFramesTable(dfs map[string]*dataframe.DataFrame) error {
	names := make([]string, 0, len(dfs))
	for name := range dfs {
		names = append(names, name)
	}
	sort.Strings(names)

	for i, name := range names {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("=== %s (%d rows x %d cols) ===\n", name, dfs[name].Nrow(), dfs[name].Ncol())
		fmt.Println(dfs[name])
	}
	return nil
}


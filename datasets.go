package godytuesday

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

const contentsPath = "/repos/" + tidyTuesdayRepo + "/contents/data"

// supportedDataExts lists file extensions that can be parsed into DataFrames.
var supportedDataExts = map[string]bool{
	".csv":  true,
	".tsv":  true,
	".json": true,
}

// isSupportedDataFile checks if a filename has a parseable data extension.
func isSupportedDataFile(name string) bool {
	ext := strings.ToLower(fileExt(name))
	return supportedDataExts[ext]
}

// contentsURL builds the GitHub API URL for a dataset directory.
func (c *Client) contentsURL(date string) string {
	return c.baseURL + contentsPath + "/" + date[:4] + "/" + date
}

// yearContentsURL builds the GitHub API URL for a year's dataset listing.
func (c *Client) yearContentsURL(year int) string {
	return c.baseURL + contentsPath + "/" + strconv.Itoa(year)
}

// dataRootURL builds the GitHub API URL for the data/ root listing.
func (c *Client) dataRootURL() string {
	return c.baseURL + contentsPath
}

// rawFileURL builds the raw.githubusercontent.com URL for a dataset file.
func rawFileURL(date, filename string) string {
	return githubRawBase + "/" + tidyTuesdayRepo + "/main/data/" + date[:4] + "/" + date + "/" + filename
}

// listDatasetFiles returns the data files (not readme) for a given dataset date.
func listDatasetFiles(ctx context.Context, client *Client, date string) ([]string, error) {
	entries, err := client.listContents(ctx, client.contentsURL(date))
	if err != nil {
		return nil, fmt.Errorf("listing dataset %s: %w", date, err)
	}

	var files []string
	for _, e := range entries {
		if e.Type != "file" {
			continue
		}
		lower := strings.ToLower(e.Name)
		if lower == "readme.md" || lower == "readme" {
			continue
		}
		if !isSupportedDataFile(lower) {
			continue
		}
		files = append(files, e.Name)
	}
	return files, nil
}

// fetchDatasets lists datasets for a specific year by querying GitHub Contents API.
func fetchDatasets(ctx context.Context, client *Client, year int) ([]Dataset, error) {
	entries, err := client.listContents(ctx, client.yearContentsURL(year))
	if err != nil {
		return nil, fmt.Errorf("listing datasets for %d: %w", year, err)
	}

	var datasets []Dataset
	for _, e := range entries {
		if e.Type != "dir" {
			continue
		}
		datasets = append(datasets, Dataset{
			Date:  e.Name,
			Title: e.Name,
			URL:   "https://github.com/" + tidyTuesdayRepo + "/tree/main/data/" + strconv.Itoa(year) + "/" + e.Name,
		})
	}
	return datasets, nil
}

// fetchAvailableYears lists the year directories under data/.
func fetchAvailableYears(ctx context.Context, client *Client) ([]int, error) {
	entries, err := client.listContents(ctx, client.dataRootURL())
	if err != nil {
		return nil, fmt.Errorf("listing data root: %w", err)
	}

	var years []int
	for _, e := range entries {
		if e.Type != "dir" {
			continue
		}
		y, err := strconv.Atoi(e.Name)
		if err != nil {
			continue
		}
		years = append(years, y)
	}
	return years, nil
}

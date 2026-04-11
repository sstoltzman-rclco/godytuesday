package godytuesday

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-gota/gota/dataframe"
)

// parseDataFrame reads raw file content and returns a DataFrame based on the file extension.
func parseDataFrame(filename string, data []byte) (*dataframe.DataFrame, error) {
	ext := strings.ToLower(fileExt(filename))
	switch ext {
	case ".csv":
		df := dataframe.ReadCSV(strings.NewReader(string(data)))
		if df.Err != nil {
			return nil, fmt.Errorf("parsing CSV %s: %w", filename, df.Err)
		}
		return &df, nil
	case ".tsv":
		df := dataframe.ReadCSV(strings.NewReader(string(data)), dataframe.WithDelimiter('\t'))
		if df.Err != nil {
			return nil, fmt.Errorf("parsing TSV %s: %w", filename, df.Err)
		}
		return &df, nil
	case ".json":
		df, err := parseJSON(data)
		if err != nil {
			return nil, fmt.Errorf("parsing JSON %s: %w", filename, err)
		}
		return df, nil
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
}

// parseJSON attempts to parse JSON data into a DataFrame.
// Supports both JSON arrays of objects and single JSON objects.
func parseJSON(data []byte) (*dataframe.DataFrame, error) {
	// Try array of objects first (most common)
	var records []map[string]interface{}
	if err := json.Unmarshal(data, &records); err == nil {
		if len(records) == 0 {
			df := dataframe.New()
			return &df, nil
		}
		df := dataframe.LoadMaps(records)
		if df.Err != nil {
			return nil, df.Err
		}
		return &df, nil
	}

	// Try single object (wrap in array)
	var single map[string]interface{}
	if err := json.Unmarshal(data, &single); err == nil {
		// Check if values are arrays (columnar format like {"col1": [1,2], "col2": [3,4]})
		isColumnar := false
		for _, v := range single {
			if _, ok := v.([]interface{}); ok {
				isColumnar = true
				break
			}
		}
		if isColumnar {
			return parseColumnarJSON(single)
		}
		// Single row object
		df := dataframe.LoadMaps([]map[string]interface{}{single})
		if df.Err != nil {
			return nil, df.Err
		}
		return &df, nil
	}

	return nil, fmt.Errorf("JSON is not an array of objects or a single object")
}

// parseColumnarJSON handles JSON in columnar format: {"col1": [v1, v2], "col2": [v3, v4]}
func parseColumnarJSON(data map[string]interface{}) (*dataframe.DataFrame, error) {
	// Convert columnar to row-based
	var nRows int
	for _, v := range data {
		arr, ok := v.([]interface{})
		if ok {
			nRows = len(arr)
			break
		}
	}
	if nRows == 0 {
		df := dataframe.New()
		return &df, nil
	}

	records := make([]map[string]interface{}, nRows)
	for i := range records {
		records[i] = make(map[string]interface{})
	}
	for col, v := range data {
		arr, ok := v.([]interface{})
		if !ok {
			// Scalar value — repeat for all rows
			for i := range records {
				records[i][col] = v
			}
			continue
		}
		for i, val := range arr {
			if i < nRows {
				records[i][col] = val
			}
		}
	}

	df := dataframe.LoadMaps(records)
	if df.Err != nil {
		return nil, df.Err
	}
	return &df, nil
}

// fileExt returns the file extension including the dot.
func fileExt(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[i:]
		}
	}
	return ""
}

// fileBaseName returns the filename without its extension.
func fileBaseName(name string) string {
	ext := fileExt(name)
	if ext == "" {
		return name
	}
	return name[:len(name)-len(ext)]
}

// downloadFile fetches a single file from a dataset, using cache if enabled.
func downloadFile(ctx context.Context, client *Client, cfg *config, date, filename string) ([]byte, error) {
	// Try cache first
	if cfg.useCache {
		cached, err := cacheRead(cfg.cacheDir, date, filename)
		if err != nil {
			return nil, err
		}
		if cached != nil {
			return cached, nil
		}
	}

	// Download from GitHub
	url := rawFileURL(date, filename)
	data, err := client.fetchRaw(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", filename, err)
	}

	// Cache the result
	if cfg.useCache {
		if writeErr := cacheWrite(cfg.cacheDir, date, filename, data); writeErr != nil {
			// Non-fatal: log but don't fail the download
			_ = writeErr
		}
	}

	return data, nil
}

// downloadAndParse fetches a file and parses it into a DataFrame.
func downloadAndParse(ctx context.Context, client *Client, cfg *config, date, filename string) (*dataframe.DataFrame, error) {
	data, err := downloadFile(ctx, client, cfg, date, filename)
	if err != nil {
		return nil, err
	}
	return parseDataFrame(filename, data)
}

// downloadAllFiles downloads all data files for a date and returns them as DataFrames.
func downloadAllFiles(ctx context.Context, client *Client, cfg *config, date string) (map[string]*dataframe.DataFrame, error) {
	files, err := listDatasetFiles(ctx, client, date)
	if err != nil {
		return nil, err
	}

	// Filter files if specific ones were requested
	if len(cfg.files) > 0 {
		files = filterFiles(files, cfg.files)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no data files found for %s", date)
	}

	result := make(map[string]*dataframe.DataFrame, len(files))
	for _, f := range files {
		df, err := downloadAndParse(ctx, client, cfg, date, f)
		if err != nil {
			return nil, fmt.Errorf("processing %s: %w", f, err)
		}
		result[fileBaseName(f)] = df
	}
	return result, nil
}

// filterFiles returns only files whose names match the requested list.
// Matches with or without extension.
func filterFiles(available, requested []string) []string {
	want := make(map[string]bool, len(requested))
	for _, r := range requested {
		want[r] = true
		want[fileBaseName(r)] = true
	}

	var result []string
	for _, f := range available {
		if want[f] || want[fileBaseName(f)] {
			result = append(result, f)
		}
	}
	return result
}

package godytuesday

import (
	"context"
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
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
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

// downloadRawFile fetches a raw file from GitHub.
func downloadRawFile(ctx context.Context, client *Client, url string) ([]byte, error) {
	// TODO: implement HTTP GET with auth headers
	_ = ctx
	_ = client
	_ = url
	return nil, errNotImplemented
}

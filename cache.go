package godytuesday

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	cacheMu  sync.RWMutex
	cacheDir string
)

// defaultCacheDir returns the default cache directory (~/.godytuesday/cache/).
func defaultCacheDir() string {
	if dir := os.Getenv("GODYTUESDAY_CACHE_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".godytuesday", "cache")
	}
	return filepath.Join(home, ".godytuesday", "cache")
}

// SetCacheDir configures the local cache directory.
func SetCacheDir(path string) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cacheDir = path
}

// GetCacheDir returns the current cache directory.
func GetCacheDir() string {
	cacheMu.RLock()
	defer cacheMu.RUnlock()
	if cacheDir == "" {
		return defaultCacheDir()
	}
	return cacheDir
}

// ClearCache removes all cached files.
func ClearCache() error {
	dir := GetCacheDir()
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("clearing cache: %w", err)
	}
	return nil
}

// cachePath returns the filesystem path for a cached file.
// Cache layout: <cacheDir>/<date>/<filename>
func cachePath(baseDir, date, filename string) string {
	return filepath.Join(baseDir, date, filename)
}

// cacheRead attempts to read a cached file. Returns nil, nil if not found.
func cacheRead(baseDir, date, filename string) ([]byte, error) {
	path := cachePath(baseDir, date, filename)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading cache %s: %w", path, err)
	}
	return data, nil
}

// cacheWrite stores file content in the cache.
func cacheWrite(baseDir, date, filename string, data []byte) error {
	path := cachePath(baseDir, date, filename)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating cache dir %s: %w", dir, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing cache %s: %w", path, err)
	}
	return nil
}

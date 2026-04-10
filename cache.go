package godytuesday

import (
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
		return err
	}
	return nil
}

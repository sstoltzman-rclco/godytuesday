package godytuesday

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetGetCacheDir(t *testing.T) {
	// Save and restore original state
	original := GetCacheDir()
	defer SetCacheDir("")
	defer func() {
		cacheMu.Lock()
		cacheDir = ""
		cacheMu.Unlock()
	}()

	custom := "/tmp/test-godytuesday-cache"
	SetCacheDir(custom)
	got := GetCacheDir()
	if got != custom {
		t.Errorf("GetCacheDir() = %q, want %q", got, custom)
	}

	// Reset to default
	SetCacheDir("")
	got = GetCacheDir()
	if got == custom {
		t.Errorf("GetCacheDir() should have returned default, got %q", got)
	}
	_ = original
}

func TestCacheReadWrite(t *testing.T) {
	tmpDir := t.TempDir()

	// Write to cache
	data := []byte("col1,col2\nval1,val2\n")
	err := cacheWrite(tmpDir, "2024-01-16", "test.csv", data)
	if err != nil {
		t.Fatalf("cacheWrite() error = %v", err)
	}

	// Verify file exists
	path := filepath.Join(tmpDir, "2024-01-16", "test.csv")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("cached file not created at %s", path)
	}

	// Read from cache
	got, err := cacheRead(tmpDir, "2024-01-16", "test.csv")
	if err != nil {
		t.Fatalf("cacheRead() error = %v", err)
	}
	if string(got) != string(data) {
		t.Errorf("cacheRead() = %q, want %q", got, data)
	}
}

func TestCacheReadMiss(t *testing.T) {
	tmpDir := t.TempDir()

	got, err := cacheRead(tmpDir, "2024-01-16", "nonexistent.csv")
	if err != nil {
		t.Fatalf("cacheRead() error = %v", err)
	}
	if got != nil {
		t.Errorf("cacheRead() = %v, want nil for cache miss", got)
	}
}

func TestClearCache(t *testing.T) {
	tmpDir := t.TempDir()
	cacheSubDir := filepath.Join(tmpDir, "cleartest")

	// Set cache dir to our temp dir
	original := GetCacheDir()
	SetCacheDir(cacheSubDir)
	defer SetCacheDir("")
	defer func() {
		cacheMu.Lock()
		cacheDir = ""
		cacheMu.Unlock()
	}()

	// Write some data
	err := cacheWrite(cacheSubDir, "2024-01-16", "test.csv", []byte("data"))
	if err != nil {
		t.Fatalf("cacheWrite() error = %v", err)
	}

	// Clear
	err = ClearCache()
	if err != nil {
		t.Fatalf("ClearCache() error = %v", err)
	}

	// Verify directory is gone
	if _, err := os.Stat(cacheSubDir); !os.IsNotExist(err) {
		t.Errorf("cache directory still exists after ClearCache()")
	}

	_ = original
}

func TestCachePath(t *testing.T) {
	got := cachePath("/tmp/cache", "2024-01-16", "data.csv")
	want := filepath.Join("/tmp/cache", "2024-01-16", "data.csv")
	if got != want {
		t.Errorf("cachePath() = %q, want %q", got, want)
	}
}

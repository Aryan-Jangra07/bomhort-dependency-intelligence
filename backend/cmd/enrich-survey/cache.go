package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Fact is one answer from one source, with its provenance: which source, when
// it was fetched, and what the outcome was.
type Fact struct {
	Source  string  `json:"source"`
	Key     string  `json:"key"`
	Outcome Outcome `json:"outcome"`
	Cause   string  `json:"cause,omitempty"`
	// Value is the default (latest) version for deps.dev, or the raw cycles
	// JSON for endoflife.date.
	Value string `json:"value,omitempty"`
	// Versions is deps.dev's full list of published versions.
	Versions  []string  `json:"versions,omitempty"`
	FetchedAt time.Time `json:"fetched_at"`
}

// Cache is a file-backed store of definite facts, so reruns do not repeat
// requests. Not-evaluated facts are never stored: a rerun retries them.
type Cache struct {
	mu    sync.Mutex
	path  string
	facts map[string]Fact
}

func cacheKey(source, key string) string { return source + "|" + key }

// LoadCache reads the cache at path. A missing file is an empty cache.
func LoadCache(path string) (*Cache, error) {
	c := &Cache{path: path, facts: map[string]Fact{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &c.facts); err != nil {
		return nil, err
	}
	return c, nil
}

// Get returns the cached fact for source and key.
func (c *Cache) Get(source, key string) (Fact, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, ok := c.facts[cacheKey(source, key)]
	return f, ok
}

// Put stores f if its outcome is definite and reports whether it did.
func (c *Cache) Put(f Fact) bool {
	if !f.Outcome.Definite() {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.facts[cacheKey(f.Source, f.Key)] = f
	return true
}

// Save writes the cache atomically: a temp file in the same directory, then a
// rename, so an interrupted save never leaves a truncated cache behind.
func (c *Cache) Save() error {
	c.mu.Lock()
	data, err := json.Marshal(c.facts)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".facts-*.json")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), c.path)
}

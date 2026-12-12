package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCachePutRefusesNotEvaluated(t *testing.T) {
	c, _ := LoadCache(filepath.Join(t.TempDir(), "facts.json"))
	if c.Put(Fact{Source: "deps.dev", Key: "NPM:x", Outcome: OutcomeNotEvaluated, Cause: "timeout"}) {
		t.Fatal("Put stored a not-evaluated fact")
	}
	if _, ok := c.Get("deps.dev", "NPM:x"); ok {
		t.Fatal("Get found a not-evaluated fact")
	}
}

func TestCacheRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "facts.json")
	c, _ := LoadCache(path)
	at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	ok := Fact{Source: "deps.dev", Key: "NPM:a", Outcome: OutcomeOK, Value: "2.0.0", Versions: []string{"1.0.0", "2.0.0"}, FetchedAt: at}
	nf := Fact{Source: "deps.dev", Key: "NPM:b", Outcome: OutcomeNotFound, FetchedAt: at}
	c.Put(ok)
	c.Put(nf)
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	c2, err := LoadCache(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []Fact{ok, nf} {
		got, found := c2.Get(want.Source, want.Key)
		if !found || got.Outcome != want.Outcome || got.Value != want.Value || !got.FetchedAt.Equal(want.FetchedAt) || len(got.Versions) != len(want.Versions) {
			t.Errorf("Get(%q) = %+v, %v; want %+v", want.Key, got, found, want)
		}
	}
}

func TestLoadCacheMissingFile(t *testing.T) {
	c, err := LoadCache(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil || c == nil {
		t.Fatalf("LoadCache(missing) = %v, %v; want empty cache, nil", c, err)
	}
	if _, ok := c.Get("deps.dev", "anything"); ok {
		t.Fatal("empty cache returned a fact")
	}
}

func TestCacheSaveAfterPartialRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "facts.json")
	c, _ := LoadCache(path)
	c.Put(Fact{Source: "deps.dev", Key: "NPM:first", Outcome: OutcomeOK, Value: "1.0.0"})
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	c.Put(Fact{Source: "deps.dev", Key: "NPM:second", Outcome: OutcomeOK, Value: "1.0.0"})
	c2, _ := LoadCache(path)
	if _, ok := c2.Get("deps.dev", "NPM:first"); !ok {
		t.Error("saved fact lost")
	}
	if _, ok := c2.Get("deps.dev", "NPM:second"); ok {
		t.Error("unsaved fact present after reload")
	}
}

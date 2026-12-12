package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seebom-labs/bomhort/backend/internal/ratelimit"
)

type fixtureSources struct {
	dd    *DepsDev
	eol   *EOLClient
	mu    sync.Mutex
	paths []string
}

func newFixtureSources(t *testing.T) *fixtureSources {
	t.Helper()
	fs := &fixtureSources{}
	dd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fs.mu.Lock()
		fs.paths = append(fs.paths, r.URL.EscapedPath())
		fs.mu.Unlock()
		if strings.Contains(r.URL.Path, "lodash") {
			w.Write([]byte(twoVersions))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	eol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"cycle":"10","eol":"2024-06-30"},{"cycle":"12","eol":false}]`))
	}))
	t.Cleanup(dd.Close)
	t.Cleanup(eol.Close)
	cache, _ := LoadCache(filepath.Join(t.TempDir(), "facts.json"))
	stats := NewStats()
	fast := ratelimit.NewTokenBucket(1000, 1000)
	fs.dd = &DepsDev{BaseURL: dd.URL, HTTP: dd.Client(), Limiter: fast, Cache: cache, Stats: stats}
	fs.eol = &EOLClient{BaseURL: eol.URL, HTTP: eol.Client(), Limiter: fast, Cache: cache, Stats: stats}
	return fs
}

func rowByPURL(r Result, purl string) (Row, bool) {
	for _, row := range r.Rows {
		if row.PURL == purl {
			return row, true
		}
	}
	return Row{}, false
}

var fixtureNow = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)

func TestSurveyFixture(t *testing.T) {
	src := newFixtureSources(t)
	res, err := Survey(context.Background(), "fixture", "testdata/corpus", src.dd, src.eol, fixtureNow)
	if err != nil {
		t.Fatal(err)
	}
	if res.SBOMs != 1 || len(res.ParseErrors) != 1 || !strings.Contains(res.ParseErrors[0], "broken.json") {
		t.Fatalf("SBOMs = %d, ParseErrors = %v", res.SBOMs, res.ParseErrors)
	}
	lodash, ok := rowByPURL(res, "pkg:npm/lodash@1.0.0")
	if !ok || lodash.Latest.Outcome != OutcomeOK || lodash.Distance != "major:1" || !lodash.VersionPublished || lodash.Ecosystem != "npm" {
		t.Errorf("lodash row = %+v", lodash)
	}
	gone, _ := rowByPURL(res, "pkg:golang/github.com/example/gone@v1.0.0")
	if gone.Latest.Outcome != OutcomeNotFound || gone.Distance != "" {
		t.Errorf("gone row = %+v", gone)
	}
	nover, _ := rowByPURL(res, "pkg:npm/noversion")
	if nover.Latest.Outcome != OutcomeUnsupported || nover.Latest.Cause != causeNoUsableVersion {
		t.Errorf("noversion row = %+v", nover)
	}
	placeholder, _ := rowByPURL(res, "pkg:maven/com.example/lib@unknown")
	if placeholder.Latest.Outcome != OutcomeUnsupported || placeholder.Latest.Cause != causeNoUsableVersion {
		t.Errorf("placeholder row = %+v", placeholder)
	}
	for _, p := range src.paths {
		if strings.Contains(p, "noversion") {
			t.Errorf("deps.dev was asked about noversion: %s", p)
		}
	}
	deb, _ := rowByPURL(res, "pkg:deb/debian/libc6@2.31-13?arch=amd64&distro=debian-10")
	if deb.EOLProduct != "debian" || deb.EOLCycle != "10" || deb.EOLStatus != "eol" || deb.Latest.Outcome != OutcomeUnsupported || deb.Latest.Cause != "" {
		t.Errorf("deb row = %+v", deb)
	}
	if lodash.EOL.Outcome != OutcomeUnmapped {
		t.Errorf("lodash EOL = %+v, want unmapped", lodash.EOL)
	}
}

// Two images built on the same base share byte-identical OS package URLs;
// both SBOMs must count for the shared base, not only the first one seen.
func TestSurveyCountsEverySBOMOfASharedPURL(t *testing.T) {
	data, err := os.ReadFile("testdata/corpus/one.spdx.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"a.spdx.json", "b.spdx.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	src := newFixtureSources(t)
	res, err := Survey(context.Background(), "two", dir, src.dd, src.eol, fixtureNow)
	if err != nil {
		t.Fatal(err)
	}
	deb, _ := rowByPURL(res, "pkg:deb/debian/libc6@2.31-13?arch=amd64&distro=debian-10")
	if !reflect.DeepEqual(deb.SBOMs, []string{"a.spdx.json", "b.spdx.json"}) {
		t.Errorf("deb row SBOMs = %v", deb.SBOMs)
	}
	if want := "| debian | 10 | eol | 2 | 1 | a.spdx.json, b.spdx.json |"; !strings.Contains(coverageMarkdown(res), want) {
		t.Errorf("coverage missing %q", want)
	}
}

func TestSurveyCanceledContext(t *testing.T) {
	src := newFixtureSources(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	res, err := Survey(ctx, "fixture", "testdata/corpus", src.dd, src.eol, fixtureNow)
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("Survey did not return promptly after cancel")
	}
	lodash, _ := rowByPURL(res, "pkg:npm/lodash@1.0.0")
	if lodash.Latest.Outcome != OutcomeNotEvaluated || lodash.Latest.Cause != "canceled" {
		t.Errorf("lodash row = %+v", lodash)
	}
	if _, ok := src.dd.Cache.Get(sourceDepsDev, "NPM:lodash"); ok {
		t.Error("canceled lookup was cached")
	}
}

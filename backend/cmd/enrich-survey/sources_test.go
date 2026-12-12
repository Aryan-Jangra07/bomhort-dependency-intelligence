package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/seebom-labs/bomhort/backend/internal/depsdev"
	"github.com/seebom-labs/bomhort/backend/internal/ratelimit"
)

func newTestDepsDev(t *testing.T, h http.HandlerFunc) (*DepsDev, *int32) {
	t.Helper()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	cache, _ := LoadCache(filepath.Join(t.TempDir(), "facts.json"))
	return &DepsDev{
		BaseURL: srv.URL,
		HTTP:    srv.Client(),
		Limiter: ratelimit.NewTokenBucket(1000, 1000),
		Cache:   cache,
		Stats:   NewStats(),
	}, &hits
}

const twoVersions = `{"versions":[{"versionKey":{"version":"1.0.0"},"isDefault":false},{"versionKey":{"version":"2.0.0"},"isDefault":true}]}`

func TestDepsDevLatestOK(t *testing.T) {
	var path, ua string
	d, _ := newTestDepsDev(t, func(w http.ResponseWriter, r *http.Request) {
		path, ua = r.URL.EscapedPath(), r.Header.Get("User-Agent")
		w.Write([]byte(twoVersions))
	})
	f := d.Latest(context.Background(), depsdev.PackageVersion{System: "NPM", Name: "@scope/pkg", Version: "1.0.0"})
	if f.Outcome != OutcomeOK || f.Value != "2.0.0" || f.Source != "deps.dev" || !reflect.DeepEqual(f.Versions, []string{"1.0.0", "2.0.0"}) {
		t.Errorf("Latest = %+v", f)
	}
	// url.PathEscape keeps "@" (valid in a path segment) and escapes "/",
	// the same encoding internal/depsdev uses against the live API.
	if path != "/v3/systems/npm/packages/@scope%2Fpkg" {
		t.Errorf("path = %q", path)
	}
	if ua != "bomhort-enrich-survey" {
		t.Errorf("User-Agent = %q", ua)
	}
}

func TestDepsDevLatestCachedNoSecondRequest(t *testing.T) {
	d, hits := newTestDepsDev(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(twoVersions)) })
	pv := depsdev.PackageVersion{System: "NPM", Name: "a", Version: "1.0.0"}
	d.Latest(context.Background(), pv)
	d.Latest(context.Background(), pv)
	if *hits != 1 {
		t.Errorf("server hits = %d, want 1", *hits)
	}
}

func TestDepsDevLatest429NotCached(t *testing.T) {
	d, hits := newTestDepsDev(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	pv := depsdev.PackageVersion{System: "NPM", Name: "a", Version: "1.0.0"}
	f := d.Latest(context.Background(), pv)
	d.Latest(context.Background(), pv)
	if f.Outcome != OutcomeNotEvaluated || f.Cause != "rate-limited" {
		t.Errorf("Latest = %+v", f)
	}
	if *hits != 2 {
		t.Errorf("server hits = %d, want 2", *hits)
	}
	if got := d.Stats.Summary()["deps.dev"].Causes["rate-limited"]; got != 2 {
		t.Errorf("rate-limited count = %d, want 2", got)
	}
}

func TestDepsDevLatest404(t *testing.T) {
	d, hits := newTestDepsDev(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })
	pv := depsdev.PackageVersion{System: "NPM", Name: "gone", Version: "1.0.0"}
	f := d.Latest(context.Background(), pv)
	d.Latest(context.Background(), pv)
	if f.Outcome != OutcomeNotFound || *hits != 1 {
		t.Errorf("Latest = %+v, hits = %d", f, *hits)
	}
}

func TestDepsDevLatestNoDefault(t *testing.T) {
	d, _ := newTestDepsDev(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"versions":[{"versionKey":{"version":"1.0.0"},"isDefault":false}]}`))
	})
	f := d.Latest(context.Background(), depsdev.PackageVersion{System: "NPM", Name: "a", Version: "1.0.0"})
	if f.Outcome != OutcomeNotFound || f.Cause != "no-default-version" {
		t.Errorf("Latest = %+v", f)
	}
}

func TestEOLCyclesBoolAndDate(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.Write([]byte(`[{"cycle":"10","eol":"2024-06-30"},{"cycle":"12","eol":false}]`))
	}))
	defer srv.Close()
	cache, _ := LoadCache(filepath.Join(t.TempDir(), "facts.json"))
	e := &EOLClient{BaseURL: srv.URL, HTTP: srv.Client(), Limiter: ratelimit.NewTokenBucket(1000, 1000), Cache: cache, Stats: NewStats()}
	cycles, f := e.Cycles(context.Background(), "debian")
	want := []Cycle{{"10", "2024-06-30"}, {"12", "false"}}
	if f.Outcome != OutcomeOK || !reflect.DeepEqual(cycles, want) {
		t.Errorf("Cycles = %+v, %+v", cycles, f)
	}
	if path != "/api/debian.json" {
		t.Errorf("path = %q", path)
	}
}

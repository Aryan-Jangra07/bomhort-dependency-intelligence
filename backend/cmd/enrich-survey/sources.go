package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/seebom-labs/bomhort/backend/internal/depsdev"
	"github.com/seebom-labs/bomhort/backend/internal/ratelimit"
)

const (
	userAgent       = "bomhort-enrich-survey"
	maxResponseSize = 32 << 20
	sourceDepsDev   = "deps.dev"
	sourceEOL       = "endoflife.date"
)

func defaultHTTPClient() *http.Client { return &http.Client{Timeout: 20 * time.Second} }

// get performs one rate-limited GET, records it in stats and returns the
// outcome and, for 200, the (size-capped) body.
func get(ctx context.Context, client *http.Client, limiter *ratelimit.TokenBucket, stats *Stats, source, u string) (Outcome, string, []byte) {
	if err := limiter.Wait(ctx); err != nil {
		o, cause := ClassifyHTTP(0, err)
		return o, cause, nil
	}
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return OutcomeNotEvaluated, "bad-request", nil
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		o, cause := ClassifyHTTP(0, err)
		stats.Record(source, time.Since(start), o, cause)
		return o, cause, nil
	}
	defer resp.Body.Close()
	o, cause := ClassifyHTTP(resp.StatusCode, nil)
	var body []byte
	if o == OutcomeOK {
		body, err = io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
		if err != nil {
			o, cause = ClassifyHTTP(0, err)
		}
	}
	stats.Record(source, time.Since(start), o, cause)
	return o, cause, body
}

// DepsDev looks up a package's default (latest) version and its published
// versions on deps.dev.
type DepsDev struct {
	BaseURL string
	HTTP    *http.Client
	Limiter *ratelimit.TokenBucket
	Cache   *Cache
	Stats   *Stats
}

type depsDevPackage struct {
	Versions []struct {
		VersionKey struct {
			Version string `json:"version"`
		} `json:"versionKey"`
		IsDefault bool `json:"isDefault"`
	} `json:"versions"`
}

// Latest returns the deps.dev fact for pv's package (the version in pv is not
// part of the lookup: one request answers every version of a package).
func (d *DepsDev) Latest(ctx context.Context, pv depsdev.PackageVersion) Fact {
	key := pv.System + ":" + pv.Name
	if f, ok := d.Cache.Get(sourceDepsDev, key); ok {
		return f
	}
	u := fmt.Sprintf("%s/v3/systems/%s/packages/%s", d.BaseURL, strings.ToLower(pv.System), url.PathEscape(pv.Name))
	o, cause, body := get(ctx, d.HTTP, d.Limiter, d.Stats, sourceDepsDev, u)
	f := Fact{Source: sourceDepsDev, Key: key, Outcome: o, Cause: cause, FetchedAt: time.Now().UTC()}
	if o == OutcomeOK {
		var p depsDevPackage
		if err := json.Unmarshal(body, &p); err != nil {
			f.Outcome, f.Cause = OutcomeNotEvaluated, "decode"
		} else {
			for _, v := range p.Versions {
				f.Versions = append(f.Versions, v.VersionKey.Version)
				if v.IsDefault {
					f.Value = v.VersionKey.Version
				}
			}
			if f.Value == "" {
				f.Outcome, f.Cause = OutcomeNotFound, "no-default-version"
			}
		}
	}
	d.Cache.Put(f)
	return f
}

// Cycle is one release cycle from endoflife.date. EOL is "true", "false" or a
// date; the API sends either a boolean or a date string.
type Cycle struct {
	Cycle string
	EOL   string
}

type rawCycle struct {
	Cycle json.RawMessage `json:"cycle"`
	EOL   json.RawMessage `json:"eol"`
}

// rawString renders a JSON string, number or boolean as text.
func rawString(m json.RawMessage) string {
	var s string
	if json.Unmarshal(m, &s) == nil {
		return s
	}
	return strings.TrimSpace(string(m))
}

// EOLClient reads release cycles per product from endoflife.date.
type EOLClient struct {
	BaseURL string
	HTTP    *http.Client
	Limiter *ratelimit.TokenBucket
	Cache   *Cache
	Stats   *Stats
}

// Cycles returns product's cycles and the fact behind them. The raw JSON is
// cached, and parsed on every call.
func (e *EOLClient) Cycles(ctx context.Context, product string) ([]Cycle, Fact) {
	f, ok := e.Cache.Get(sourceEOL, product)
	if !ok {
		o, cause, body := get(ctx, e.HTTP, e.Limiter, e.Stats, sourceEOL, e.BaseURL+"/api/"+url.PathEscape(product)+".json")
		f = Fact{Source: sourceEOL, Key: product, Outcome: o, Cause: cause, Value: string(body), FetchedAt: time.Now().UTC()}
	}
	if f.Outcome != OutcomeOK {
		e.Cache.Put(f)
		return nil, f
	}
	var raw []rawCycle
	if err := json.Unmarshal([]byte(f.Value), &raw); err != nil {
		f.Outcome, f.Cause, f.Value = OutcomeNotEvaluated, "decode", ""
		return nil, f
	}
	e.Cache.Put(f)
	cycles := make([]Cycle, 0, len(raw))
	for _, r := range raw {
		cycles = append(cycles, Cycle{Cycle: rawString(r.Cycle), EOL: rawString(r.EOL)})
	}
	return cycles, f
}

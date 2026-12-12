package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/seebom-labs/bomhort/backend/internal/depsdev"
	"github.com/seebom-labs/bomhort/backend/internal/sbom"
)

// causeNoUsableVersion marks a PURL of an ecosystem deps.dev covers whose
// version is missing or a placeholder ("unknown", "${…}"): an SBOM input
// problem, reported apart from ecosystems the source does not cover.
const causeNoUsableVersion = "no-usable-version"

// depsDevTypes are the PURL types depsdev.ExtractPackageVersion maps.
var depsDevTypes = map[string]bool{"npm": true, "pypi": true, "maven": true, "golang": true, "cargo": true, "nuget": true}

// Row is everything learned about one distinct package URL in a corpus.
type Row struct {
	Corpus, SBOM, PURL, Ecosystem, Version string
	// SBOMs lists every SBOM file the PURL appears in (SBOM is the first).
	SBOMs []string

	Latest Fact
	// VersionPublished is whether Version is in deps.dev's version list.
	VersionPublished bool
	// Distance is "major:N", "minor:N", "patch:N", "current", "ahead",
	// "not-comparable", or "" when there is no latest version.
	Distance string

	EOLProduct, EOLCycle, EOLStatus string
	EOL                             Fact
}

// Result is one survey run over one corpus.
type Result struct {
	Corpus      string
	RunAt       time.Time
	SourceURLs  []string
	SBOMs       int
	Packages    int
	ParseErrors []string
	Rows        []Row
	Stats       map[string]SourceStats
}

// Survey parses every SBOM in dir and asks deps.dev and endoflife.date about
// each distinct package URL. Unparseable files are recorded in ParseErrors,
// not returned as errors; a canceled context turns the remaining lookups into
// not-evaluated rows instead of aborting.
func Survey(ctx context.Context, corpus, dir string, dd *DepsDev, eol *EOLClient, now time.Time) (Result, error) {
	res := Result{Corpus: corpus, RunAt: now, SourceURLs: []string{dd.BaseURL, eol.BaseURL}}
	files, err := sbomFiles(dir)
	if err != nil {
		return res, err
	}
	seen := map[string]int{} // PURL → index in res.Rows
	for _, path := range files {
		name := filepath.Base(path)
		data, err := os.ReadFile(path)
		if err != nil {
			res.ParseErrors = append(res.ParseErrors, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		parsed, err := sbom.Parse(bytes.NewReader(data), name, "")
		if err != nil {
			res.ParseErrors = append(res.ParseErrors, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		res.SBOMs++
		for _, purl := range parsed.Packages.PackagePURLs {
			if purl == "" {
				continue
			}
			res.Packages++
			if i, ok := seen[purl]; ok {
				row := &res.Rows[i]
				if row.SBOMs[len(row.SBOMs)-1] != name {
					row.SBOMs = append(row.SBOMs, name)
				}
				continue
			}
			seen[purl] = len(res.Rows)
			row := surveyPURL(ctx, corpus, name, purl, dd, eol, now)
			row.SBOMs = []string{name}
			res.Rows = append(res.Rows, row)
		}
	}
	res.Stats = mergeStats(dd.Stats, eol.Stats)
	return res, nil
}

// sbomFiles lists the .json files in dir, sorted, skipping hidden files.
func sbomFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	sort.Strings(out)
	return out, nil
}

func surveyPURL(ctx context.Context, corpus, sbomName, purl string, dd *DepsDev, eol *EOLClient, now time.Time) Row {
	path, version, _ := splitPURL(purl)
	eco, _, _ := strings.Cut(path, "/")
	row := Row{Corpus: corpus, SBOM: sbomName, PURL: purl, Ecosystem: eco, Version: version}

	if pv, ok := depsdev.ExtractPackageVersion(purl); !ok {
		cause := ""
		if depsDevTypes[eco] {
			cause = causeNoUsableVersion
		}
		row.Latest = Fact{Source: sourceDepsDev, Key: purl, Outcome: OutcomeUnsupported, Cause: cause}
	} else {
		row.Latest = dd.Latest(ctx, pv)
		if row.Latest.Outcome == OutcomeOK {
			for _, v := range row.Latest.Versions {
				if SameVersion(v, pv.Version) {
					row.VersionPublished = true
					break
				}
			}
			row.Distance = distanceLabel(pv.Version, row.Latest.Value)
		}
	}

	product, eolVersion, ok := MatchEOL(purl)
	if !ok {
		row.EOL = Fact{Source: sourceEOL, Key: purl, Outcome: OutcomeUnmapped}
		return row
	}
	row.EOLProduct = product
	cycles, f := eol.Cycles(ctx, product)
	row.EOL = f
	if f.Outcome != OutcomeOK {
		return row
	}
	if c, ok := FindCycle(eolVersion, cycles); ok {
		row.EOLCycle, row.EOLStatus = c.Cycle, CycleStatus(c, now)
	} else {
		row.EOLStatus = "cycle-not-found"
	}
	return row
}

func distanceLabel(current, latest string) string {
	d, ok := VersionDistance(current, latest)
	switch {
	case !ok:
		return "not-comparable"
	case d.Ahead:
		return "ahead"
	case d.Major > 0:
		return fmt.Sprintf("major:%d", d.Major)
	case d.Minor > 0:
		return fmt.Sprintf("minor:%d", d.Minor)
	case d.Patch > 0:
		return fmt.Sprintf("patch:%d", d.Patch)
	default:
		return "current"
	}
}

// mergeStats combines the summaries of the given stats (which may be the same
// object).
func mergeStats(all ...*Stats) map[string]SourceStats {
	out := map[string]SourceStats{}
	done := map[*Stats]bool{}
	for _, s := range all {
		if s == nil || done[s] {
			continue
		}
		done[s] = true
		for k, v := range s.Summary() {
			out[k] = v
		}
	}
	return out
}

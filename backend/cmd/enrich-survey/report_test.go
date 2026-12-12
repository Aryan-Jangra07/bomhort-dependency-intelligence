package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A PURL without a usable version is an SBOM input problem, not a gap in the
// source; the report must not count it as "unsupported".
func TestCoverageSeparatesNoUsableVersion(t *testing.T) {
	r := Result{Corpus: "t", RunAt: fixtureNow, Rows: []Row{
		{Ecosystem: "npm", Latest: Fact{Outcome: OutcomeOK}, EOL: Fact{Outcome: OutcomeUnmapped}},
		{Ecosystem: "npm", Latest: Fact{Outcome: OutcomeUnsupported, Cause: causeNoUsableVersion}, EOL: Fact{Outcome: OutcomeUnmapped}},
		{Ecosystem: "deb", Latest: Fact{Outcome: OutcomeUnsupported}, EOL: Fact{Outcome: OutcomeUnmapped}},
	}}
	md := coverageMarkdown(r)
	for _, want := range []string{
		"| npm | 2 | 50.0% | 0.0% | 50.0% | 0.0% | 0.0% |",
		"| deb | 1 | 0.0% | 0.0% | 0.0% | 100.0% | 0.0% |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("coverage missing %q:\n%s", want, md)
		}
	}
}

func TestWriteReports(t *testing.T) {
	row := func(purl string, o Outcome) Row {
		return Row{Corpus: "t", SBOM: "a.json", PURL: purl, Ecosystem: "npm", Version: "1.0.0",
			Latest: Fact{Source: sourceDepsDev, Outcome: o, Value: "1.0.0", FetchedAt: fixtureNow},
			EOL:    Fact{Source: sourceEOL, Outcome: OutcomeUnmapped}}
	}
	r := Result{Corpus: "t", SBOMs: 1, Packages: 4, RunAt: fixtureNow, Rows: []Row{
		row("pkg:npm/a@1.0.0", OutcomeOK),
		row("pkg:npm/b@1.0.0", OutcomeOK),
		row("pkg:npm/c@1.0.0", OutcomeNotFound),
		row("pkg:npm/d@1.0.0", OutcomeNotEvaluated),
	}}
	dir := t.TempDir()
	if err := WriteReports(dir, r); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "t-coverage.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "| npm | 4 | 50.0% | 25.0% | 0.0% | 0.0% | 25.0% |"; !strings.Contains(string(md), want) {
		t.Errorf("coverage.md missing %q:\n%s", want, md)
	}
	f, err := os.Open(filepath.Join(dir, "t-results.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 5 {
		t.Fatalf("csv rows = %d, want 5", len(recs))
	}
	header := strings.Join(recs[0], ",")
	for _, col := range []string{"latest_source", "latest_fetched_at"} {
		if !strings.Contains(header, col) {
			t.Errorf("csv header %q lacks %s", header, col)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "t-stats.json")); err != nil {
		t.Error(err)
	}
}

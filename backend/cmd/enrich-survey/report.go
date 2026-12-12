package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WriteReports writes <corpus>-coverage.md, <corpus>-results.csv and
// <corpus>-stats.json to outDir.
func WriteReports(outDir string, r Result) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, r.Corpus+"-coverage.md"), []byte(coverageMarkdown(r)), 0o644); err != nil {
		return err
	}
	if err := writeCSV(filepath.Join(outDir, r.Corpus+"-results.csv"), r.Rows); err != nil {
		return err
	}
	stats, err := json.MarshalIndent(map[string]any{
		"corpus":       r.Corpus,
		"run_at":       r.RunAt,
		"source_urls":  r.SourceURLs,
		"sboms":        r.SBOMs,
		"packages":     r.Packages,
		"distinct":     len(r.Rows),
		"parse_errors": r.ParseErrors,
		"sources":      r.Stats,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, r.Corpus+"-stats.json"), stats, 0o644)
}

func pct(n, total int) string {
	if total == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(total))
}

func coverageMarkdown(r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Coverage: %s\n\n", r.Corpus)
	fmt.Fprintf(&b, "- Run: %s\n- SBOMs parsed: %d (parse errors: %d)\n- Package references: %d, distinct package URLs: %d\n- Sources: %s\n\n",
		r.RunAt.UTC().Format(time.RFC3339), r.SBOMs, len(r.ParseErrors), r.Packages, len(r.Rows), strings.Join(r.SourceURLs, ", "))

	byEco := map[string][]Row{}
	for _, row := range r.Rows {
		byEco[row.Ecosystem] = append(byEco[row.Ecosystem], row)
	}
	ecos := make([]string, 0, len(byEco))
	for e := range byEco {
		ecos = append(ecos, e)
	}
	sort.Slice(ecos, func(i, j int) bool {
		if len(byEco[ecos[i]]) != len(byEco[ecos[j]]) {
			return len(byEco[ecos[i]]) > len(byEco[ecos[j]])
		}
		return ecos[i] < ecos[j]
	})

	b.WriteString("## Latest version (deps.dev)\n\n")
	b.WriteString("\"No usable version\" means the SBOM gives no version or a placeholder (`unknown`, `${…}`) for an ecosystem deps.dev covers: an input problem, not a gap in the source.\n\n")
	b.WriteString("| ecosystem | distinct packages | ok | not found | no usable version | unsupported | not evaluated |\n|---|---|---|---|---|---|---|\n")
	for _, e := range ecos {
		rows := byEco[e]
		c := map[Outcome]int{}
		noVersion := 0
		for _, row := range rows {
			if row.Latest.Outcome == OutcomeUnsupported && row.Latest.Cause == causeNoUsableVersion {
				noVersion++
				continue
			}
			c[row.Latest.Outcome]++
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s | %s |\n", e, len(rows),
			pct(c[OutcomeOK], len(rows)), pct(c[OutcomeNotFound], len(rows)), pct(noVersion, len(rows)),
			pct(c[OutcomeUnsupported], len(rows)), pct(c[OutcomeNotEvaluated], len(rows)))
	}

	b.WriteString("\n## Staleness of packages deps.dev answered\n\n")
	b.WriteString("| ecosystem | answered | current | behind ≥1 major | behind minor/patch only | ahead of default | not comparable | SBOM version not in deps.dev list |\n|---|---|---|---|---|---|---|---|\n")
	for _, e := range ecos {
		var ok, current, major, minor, ahead, nc, unpublished int
		for _, row := range byEco[e] {
			if row.Latest.Outcome != OutcomeOK {
				continue
			}
			ok++
			switch {
			case row.Distance == "current":
				current++
			case strings.HasPrefix(row.Distance, "major:"):
				major++
			case strings.HasPrefix(row.Distance, "minor:"), strings.HasPrefix(row.Distance, "patch:"):
				minor++
			case row.Distance == "ahead":
				ahead++
			default:
				nc++
			}
			if !row.VersionPublished {
				unpublished++
			}
		}
		if ok == 0 {
			continue
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s | %s | %s | %s |\n", e, ok,
			pct(current, ok), pct(major, ok), pct(minor, ok), pct(ahead, ok), pct(nc, ok), pct(unpublished, ok))
	}

	b.WriteString("\n## End of life (endoflife.date)\n\n")
	mapped := 0
	type cycleKey struct{ product, cycle, status string }
	sboms := map[cycleKey]map[string]bool{}
	pkgs := map[cycleKey]int{}
	eolCauses := map[string]int{}
	for _, row := range r.Rows {
		if row.EOL.Outcome == OutcomeUnmapped {
			continue
		}
		mapped++
		if row.EOL.Outcome != OutcomeOK {
			eolCauses[string(row.EOL.Outcome)+":"+row.EOL.Cause]++
			continue
		}
		k := cycleKey{row.EOLProduct, row.EOLCycle, row.EOLStatus}
		if sboms[k] == nil {
			sboms[k] = map[string]bool{}
		}
		for _, s := range row.SBOMs {
			sboms[k][s] = true
		}
		pkgs[k]++
	}
	fmt.Fprintf(&b, "Package URLs mapped to an endoflife.date product: %d of %d (%s).\n\n", mapped, len(r.Rows), pct(mapped, len(r.Rows)))
	if len(eolCauses) > 0 {
		b.WriteString("Mapped but not evaluated:")
		for _, k := range sortedKeys(eolCauses) {
			fmt.Fprintf(&b, " %s=%d", k, eolCauses[k])
		}
		b.WriteString("\n\n")
	}
	keys := make([]cycleKey, 0, len(pkgs))
	for k := range pkgs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].product != keys[j].product {
			return keys[i].product < keys[j].product
		}
		return keys[i].cycle < keys[j].cycle
	})
	b.WriteString("| product | cycle | status | SBOMs | package URLs | SBOM files |\n|---|---|---|---|---|---|\n")
	for _, k := range keys {
		names := make([]string, 0, len(sboms[k]))
		for n := range sboms[k] {
			names = append(names, n)
		}
		sort.Strings(names)
		cycle := k.cycle
		if cycle == "" {
			cycle = "-"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %s |\n", k.product, cycle, k.status, len(names), pkgs[k], strings.Join(names, ", "))
	}

	if len(r.ParseErrors) > 0 {
		b.WriteString("\n## Parse errors\n\n")
		for _, e := range r.ParseErrors {
			fmt.Fprintf(&b, "- %s\n", e)
		}
	}
	return b.String()
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func fetchedAt(f Fact) string {
	if f.FetchedAt.IsZero() {
		return ""
	}
	return f.FetchedAt.UTC().Format(time.RFC3339)
}

func writeCSV(path string, rows []Row) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Write([]string{"corpus", "sbom", "sbom_count", "purl", "ecosystem", "version",
		"latest_outcome", "latest_cause", "latest_version", "version_published", "distance", "latest_source", "latest_fetched_at",
		"eol_product", "eol_cycle", "eol_status", "eol_outcome", "eol_cause", "eol_source", "eol_fetched_at"})
	for _, r := range rows {
		w.Write([]string{r.Corpus, r.SBOM, strconv.Itoa(len(r.SBOMs)), r.PURL, r.Ecosystem, r.Version,
			string(r.Latest.Outcome), r.Latest.Cause, r.Latest.Value, strconv.FormatBool(r.VersionPublished), r.Distance, r.Latest.Source, fetchedAt(r.Latest),
			r.EOLProduct, r.EOLCycle, r.EOLStatus, string(r.EOL.Outcome), r.EOL.Cause, r.EOL.Source, fetchedAt(r.EOL)})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Command enrich-survey measures how well public enrichment sources cover the
// packages in real SBOMs. It is a research tool for the Dependency
// Intelligence mentorship proposal, not part of BOMHort's runtime.
//
//	enrich-survey survey -corpus NAME -dir DIR -cache FILE -out DIR
//	enrich-survey fetch-cncf -out DIR [-max N]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/seebom-labs/bomhort/backend/internal/ratelimit"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch os.Args[1] {
	case "survey":
		err = runSurvey(ctx, os.Args[2:])
	case "fetch-cncf":
		fs := flag.NewFlagSet("fetch-cncf", flag.ExitOnError)
		out := fs.String("out", "", "directory to download SBOMs into")
		max := fs.Int("max", 0, "limit the number of projects (0 = all)")
		fs.Parse(os.Args[2:])
		if *out == "" {
			usage()
		}
		err = FetchCNCF(ctx, *out, *max)
	default:
		usage()
	}
	if err != nil {
		log.Fatal(err)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: enrich-survey survey -corpus NAME -dir DIR -cache FILE -out DIR\n       enrich-survey fetch-cncf -out DIR [-max N]")
	os.Exit(2)
}

func runSurvey(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("survey", flag.ExitOnError)
	corpus := fs.String("corpus", "", "corpus name used in report file names")
	dir := fs.String("dir", "", "directory of SBOM .json files")
	cachePath := fs.String("cache", "", "fact cache file (created if missing)")
	out := fs.String("out", "", "output directory for reports")
	fs.Parse(args)
	if *corpus == "" || *dir == "" || *cachePath == "" || *out == "" {
		fs.Usage()
		os.Exit(2)
	}
	cache, err := LoadCache(*cachePath)
	if err != nil {
		return err
	}
	stats := NewStats()
	dd := &DepsDev{BaseURL: "https://api.deps.dev", HTTP: defaultHTTPClient(), Limiter: ratelimit.NewTokenBucket(10, 5), Cache: cache, Stats: stats}
	eol := &EOLClient{BaseURL: "https://endoflife.date", HTTP: defaultHTTPClient(), Limiter: ratelimit.NewTokenBucket(2, 2), Cache: cache, Stats: stats}

	res, surveyErr := Survey(ctx, *corpus, *dir, dd, eol, time.Now().UTC())
	// Save what was learned even when the run was interrupted.
	if err := cache.Save(); err != nil {
		return err
	}
	if surveyErr != nil {
		return surveyErr
	}
	if err := WriteReports(*out, res); err != nil {
		return err
	}
	log.Printf("%s: %d SBOMs, %d distinct package URLs, %d parse errors; reports in %s", res.Corpus, res.SBOMs, len(res.Rows), len(res.ParseErrors), *out)
	if ctx.Err() != nil {
		log.Printf("interrupted: remaining lookups are recorded as not-evaluated; rerun to retry them")
	}
	return nil
}

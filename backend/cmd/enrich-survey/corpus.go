package main

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/seebom-labs/bomhort/backend/internal/ratelimit"
)

const (
	cncfEndpoint = "https://axtwf1hkrwcy.compat.objectstorage.us-sanjose-1.oraclecloud.com"
	cncfBucket   = "cncf-project-sboms"
)

// NewestPerProject picks, per project, the SPDX SBOM of the highest version
// from keys of the form <project>/<version>/<file>_spdx.json. Subproject keys
// (four segments), other artefacts (CBOMs) and keys under a "_" prefix are
// ignored. One SBOM per project keeps big projects from dominating the corpus.
func NewestPerProject(keys []string) []string {
	best := map[string]string{} // project → key
	for _, k := range keys {
		parts := strings.Split(k, "/")
		if len(parts) != 3 || strings.HasPrefix(k, "_") || !strings.HasSuffix(k, "_spdx.json") {
			continue
		}
		cur, ok := best[parts[0]]
		if !ok || newerVersion(parts[1], strings.Split(cur, "/")[1]) {
			best[parts[0]] = k
		}
	}
	out := make([]string, 0, len(best))
	for _, k := range best {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// newerVersion reports whether a is newer than b. Parseable versions beat
// unparseable ones (a "main" build loses to any release); ties fall back to
// string order.
func newerVersion(a, b string) bool {
	va, okA := ParseVersion(a)
	vb, okB := ParseVersion(b)
	switch {
	case okA != okB:
		return okA
	case !okA:
		return a > b
	case va.Major != vb.Major:
		return va.Major > vb.Major
	case va.Minor != vb.Minor:
		return va.Minor > vb.Minor
	case va.Patch != vb.Patch:
		return va.Patch > vb.Patch
	default:
		return a > b
	}
}

type listBucketResult struct {
	IsTruncated           bool   `xml:"IsTruncated"`
	NextContinuationToken string `xml:"NextContinuationToken"`
	Contents              []struct {
		Key string `xml:"Key"`
	} `xml:"Contents"`
}

// ListBucket lists every key of a publicly readable S3-compatible bucket with
// anonymous ListObjectsV2 requests, following continuation tokens.
func ListBucket(ctx context.Context, client *http.Client, endpoint, bucket string) ([]string, error) {
	var keys []string
	token := ""
	for {
		q := url.Values{"list-type": {"2"}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/"+bucket+"?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", userAgent)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		var page listBucketResult
		err = xml.NewDecoder(io.LimitReader(resp.Body, maxResponseSize)).Decode(&page)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("list %s: HTTP %d", bucket, resp.StatusCode)
		}
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", bucket, err)
		}
		for _, c := range page.Contents {
			keys = append(keys, c.Key)
		}
		if !page.IsTruncated || page.NextContinuationToken == "" {
			return keys, nil
		}
		token = page.NextContinuationToken
	}
}

// FetchCNCF downloads the newest SPDX SBOM per CNCF project into outDir
// (skipping files already present) and writes outDir/manifest.txt. max > 0
// limits the number of projects.
func FetchCNCF(ctx context.Context, outDir string, max int) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	keys, err := ListBucket(ctx, client, cncfEndpoint, cncfBucket)
	if err != nil {
		return err
	}
	selected := NewestPerProject(keys)
	if max > 0 && len(selected) > max {
		selected = selected[:max]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	limiter := ratelimit.NewTokenBucket(5, 5)
	for _, k := range selected {
		dst := filepath.Join(outDir, filepath.Base(k))
		if _, err := os.Stat(dst); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := limiter.Wait(ctx); err != nil {
			return err
		}
		if err := download(ctx, client, cncfEndpoint+"/"+cncfBucket+"/"+k, dst); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	manifest := fmt.Sprintf("# %s/%s, newest SPDX SBOM per project, listed %s\n%s\n",
		cncfEndpoint, cncfBucket, time.Now().UTC().Format(time.RFC3339), strings.Join(selected, "\n"))
	return os.WriteFile(filepath.Join(outDir, "manifest.txt"), []byte(manifest), 0o644)
}

// download writes url's body to dst via a temp file, so an interrupted
// download never leaves a truncated SBOM that a later run would skip.
func download(ctx context.Context, client *http.Client, u, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".download-*")
	if err != nil {
		return err
	}
	if _, err := io.Copy(tmp, io.LimitReader(resp.Body, 512<<20)); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

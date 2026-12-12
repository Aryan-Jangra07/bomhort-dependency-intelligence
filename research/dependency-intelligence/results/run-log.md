# Run log (2026-12-08)

| Run | Corpus | Cache | Wall time | Requests | Result |
|---|---|---|---|---|---|
| 1 (cold) | images, 10 SBOMs | empty | under 1 min | deps.dev 251, endoflife.date 7 | `images-stats.json` |
| 1 (cold) | cncf, 220 SBOMs | empty | 17m07s (`time`) | deps.dev 9,219, endoflife.date 1 | `cncf-stats.json` |
| 2 (cached rerun) | cncf | from run 1 | seconds | 0 — run 1 had no not-evaluated lookups to retry | coverage tables identical to run 1 |

The `*-stats.json` files are from the cold runs; they describe how the sources
behaved. The `*-coverage.md` and `*-results.csv` files were regenerated from
the run-1 caches after the report gained the "no usable version" column (no
new requests were sent).

deps.dev latency in the CNCF cold run: p50 105 ms, p95 141 ms (`p50_ns`
105078588 and `p95_ns` 140665342 in `cncf-stats.json`, rounded).

For comparison, BOMHort's own deps.dev resolver is limited to 2 requests/s
(`internal/depsdev/resolver.go`, `defaultRate = 2.0`): 9,219 / 2 = 4,610 s,
about 77 minutes (computed, not measured).

Rate limits: deps.dev 10 requests/s, endoflife.date 2 requests/s, one request
at a time. Tool: `backend/cmd/enrich-survey`, Go 1.26.11. Image SBOMs:
Syft 1.57.2.

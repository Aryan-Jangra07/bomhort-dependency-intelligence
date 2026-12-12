# Coverage: images

- Run: 2026-12-08T12:03:06Z
- SBOMs parsed: 10 (parse errors: 0)
- Package references: 2847, distinct package URLs: 2611
- Sources: https://api.deps.dev, https://endoflife.date

## Latest version (deps.dev)

"No usable version" means the SBOM gives no version or a placeholder (`unknown`, `${…}`) for an ecosystem deps.dev covers: an input problem, not a gap in the source.

| ecosystem | distinct packages | ok | not found | no usable version | unsupported | not evaluated |
|---|---|---|---|---|---|---|
| deb | 2182 | 0.0% | 0.0% | 0.0% | 100.0% | 0.0% |
| npm | 356 | 99.7% | 0.3% | 0.0% | 0.0% | 0.0% |
| golang | 32 | 37.5% | 0.0% | 62.5% | 0.0% | 0.0% |
| apk | 14 | 0.0% | 0.0% | 0.0% | 100.0% | 0.0% |
| oci | 10 | 0.0% | 0.0% | 0.0% | 100.0% | 0.0% |
| pypi | 10 | 100.0% | 0.0% | 0.0% | 0.0% | 0.0% |
| generic | 6 | 0.0% | 0.0% | 0.0% | 100.0% | 0.0% |
| maven | 1 | 0.0% | 100.0% | 0.0% | 0.0% | 0.0% |

## Staleness of packages deps.dev answered

| ecosystem | answered | current | behind ≥1 major | behind minor/patch only | ahead of default | not comparable | SBOM version not in deps.dev list |
|---|---|---|---|---|---|---|---|
| npm | 355 | 18.3% | 69.9% | 11.8% | 0.0% | 0.0% | 0.3% |
| golang | 12 | 50.0% | 0.0% | 33.3% | 8.3% | 8.3% | 16.7% |
| pypi | 10 | 10.0% | 60.0% | 30.0% | 0.0% | 0.0% | 10.0% |

## End of life (endoflife.date)

Package URLs mapped to an endoflife.date product: 2204 of 2611 (84.4%).

| product | cycle | status | SBOMs | package URLs | SBOM files |
|---|---|---|---|---|---|
| alpine | 3.15 | eol | 1 | 14 | alpine_3.15.spdx.json |
| debian | 10 | eol | 2 | 432 | debian_10.spdx.json, node_16.spdx.json |
| debian | 12 | supported | 4 | 1049 | debian_12.spdx.json, golang_1.20.spdx.json, node_22.spdx.json, python_3.8.spdx.json |
| debian | 13 | supported | 1 | 469 | python_3.12.spdx.json |
| eclipse-temurin | 11 | supported | 1 | 1 | eclipse-temurin_11.spdx.json |
| go | 1.20 | eol | 1 | 2 | golang_1.20.spdx.json |
| go | 1.27 | supported | 1 | 1 | eclipse-temurin_11.spdx.json |
| nodejs | 16 | eol | 1 | 1 | node_16.spdx.json |
| nodejs | 22 | supported | 1 | 1 | node_22.spdx.json |
| python | 3.12 | supported | 1 | 1 | python_3.12.spdx.json |
| python | 3.8 | eol | 1 | 1 | python_3.8.spdx.json |
| ubuntu | 20.04 | eol | 1 | 92 | ubuntu_20.04.spdx.json |
| ubuntu | 26.04 | supported | 1 | 140 | eclipse-temurin_11.spdx.json |

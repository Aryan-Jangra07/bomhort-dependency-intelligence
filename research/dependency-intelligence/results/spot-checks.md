# Hand spot-checks (2026-12-08)

Rows from images-results.csv compared with the registries / APIs directly.

| Row | Tool said | Checked against | Result |
|---|---|---|---|
| pkg:npm/@npmcli/arborist@5.6.3 | latest 10.0.5, major:5 | registry.npmjs.org dist-tags.latest = 10.0.5 | agrees |
| pkg:pypi/mercurial@6.3.2 | latest 7.2.6, major:1 | pypi.org info.version = 7.2.6 | agrees |
| pkg:golang/stdlib@1.27.3 | deps.dev default go1.25.5, "ahead" | api.deps.dev/v3/systems/go/packages/stdlib: 356 versions, default go1.25.5, no go1.26.x or go1.27.x listed | agrees with deps.dev, but deps.dev is behind upstream Go: it cannot be the latest-version source for the Go standard library |
| ubuntu 20.04 (ubuntu:20.04 image) | eol | endoflife.date: eol 2025-05-31, extendedSupport 2030-04-23 | agrees on standard support; the paid extended support (ESM) runs to 2030, so "EOL" needs to say which support level it means |
| eclipse-temurin 11 (11.0.33.1+1) | supported | endoflife.date: eol 2032-01-31, latest 11.0.33.1+1 | agrees |

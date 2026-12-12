# BOMHort Dependency Intelligence: source coverage on real SBOMs

Research for the LFX mentorship **"BOMHort Mentorship: Dependency
Intelligence"** ([BOMHort](https://github.com/seebom-labs/BOMHort), OpenSSF,
Winter 2026).

Before proposing a design for outdated-component and end-of-life signals
(#509, #510), I wanted to know how much the candidate sources actually cover.
So I built a small survey tool on top of BOMHort's own `sbom.Parse`, `depsdev`
and `ratelimit` packages and ran it on **220 CNCF project SBOMs** and
**10 container images**.

**Start with the note:** [`research/dependency-intelligence/NOTE.md`](research/dependency-intelligence/NOTE.md)
(also as [PDF](summary/NOTE.pdf)).

![Overview](summary/1-overview.png)

![deps.dev coverage per ecosystem](summary/2-coverage.png)

![End-of-life matching on 10 images](summary/3-eol.png)

![Design sketch and questions](summary/4-design.png)

## What is in this repository

| Path | What it is |
|---|---|
| [`research/dependency-intelligence/NOTE.md`](research/dependency-intelligence/NOTE.md) | The research note: method, results, answers to the program's design questions, a design sketch, questions for the mentors and a 12-week plan |
| [`research/dependency-intelligence/results/`](research/dependency-intelligence/results/) | The raw results: every number in the note comes from these files |
| [`backend/cmd/enrich-survey/`](backend/cmd/enrich-survey/) | The survey tool (Go, standard library plus BOMHort's own packages), with tests |
| [`hack/enrich-survey/gen-image-sboms.sh`](hack/enrich-survey/gen-image-sboms.sh) | Generates the container-image SBOMs with Syft |
| [`bomhort-dependency-intelligence.patch`](bomhort-dependency-intelligence.patch) | All of the above as one patch for a BOMHort checkout |
| [`summary/`](summary/) | The summary images above and the note as PDF |

The folders mirror BOMHort's layout. The tool imports BOMHort's `internal/`
packages, so it builds and runs inside a BOMHort checkout, not on its own.

## Running it

```sh
git clone https://github.com/seebom-labs/BOMHort.git
cd BOMHort
git checkout b60d908   # the main commit this was last tested on
git apply /path/to/bomhort-dependency-intelligence.patch
cd backend
go test ./cmd/enrich-survey/
go run ./cmd/enrich-survey survey -corpus images -dir SBOM_DIR -cache cache.json -out out/
```

`fetch-cncf -out DIR` downloads the CNCF corpus; `hack/enrich-survey/gen-image-sboms.sh DIR`
generates the image SBOMs (needs Docker). The full steps are in the note's
*Reproducing* section. A cached rerun sends no requests; a run on the 10 image
SBOMs with an empty cache takes about half a minute.

The tool only reads SBOMs and queries public APIs (deps.dev, endoflife.date).
It changes nothing in BOMHort and implements none of the mentorship-reserved
issues.

## License

Apache License 2.0, the same as BOMHort. See [LICENSE](LICENSE).

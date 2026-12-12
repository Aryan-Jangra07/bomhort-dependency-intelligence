package main

import (
	"net/url"
	"strings"
	"time"
)

// EOLRule maps a package URL to an endoflife.date product and the version to
// look up in that product's cycles. This is a prototype of the
// eol-products.json table proposed in BOMHort issue #510.
type EOLRule struct {
	Name    string
	Product string
	Match   func(purl string) (version string, ok bool)
}

// splitPURL returns "type/namespace/name", the version and the qualifiers.
func splitPURL(purl string) (path, version string, qualifiers url.Values) {
	s := strings.TrimPrefix(purl, "pkg:")
	if i := strings.IndexByte(s, '#'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '?'); i >= 0 {
		qualifiers, _ = url.ParseQuery(s[i+1:])
		s = s[:i]
	}
	if i := strings.LastIndexByte(s, '@'); i > 0 {
		s, version = s[:i], s[i+1:]
	}
	if v, err := url.PathUnescape(version); err == nil {
		version = v
	}
	return strings.ToLower(s), version, qualifiers
}

// distroRule matches any package carrying a distro=<name>-<version> qualifier
// (Syft's convention for OS packages): the package says which distro release
// the image is built on.
func distroRule(name string) EOLRule {
	return EOLRule{Name: "distro=" + name, Product: name, Match: func(purl string) (string, bool) {
		_, _, q := splitPURL(purl)
		d := q.Get("distro")
		if v, ok := strings.CutPrefix(d, name+"-"); ok && v != "" {
			return v, true
		}
		return "", false
	}}
}

// pathRule matches packages whose type/namespace/name is one of paths.
func pathRule(product string, paths ...string) EOLRule {
	return EOLRule{Name: strings.Join(paths, ","), Product: product, Match: func(purl string) (string, bool) {
		p, v, _ := splitPURL(purl)
		for _, want := range paths {
			if p == want && v != "" {
				if product == "go" { // Syft writes the toolchain as "go1.20.14"
					v = strings.TrimPrefix(v, "go")
				}
				return strings.TrimPrefix(v, "v"), true
			}
		}
		return "", false
	}}
}

var eolRules = []EOLRule{
	distroRule("debian"),
	distroRule("ubuntu"),
	distroRule("alpine"),
	pathRule("go", "golang/stdlib", "generic/go"),
	// Syft labels Temurin's JDK "generic/oracle/openjdk"; only the
	// repository_url qualifier says it is an Adoptium build. Without that hint
	// the vendor is unknown and the package stays unmapped.
	{Name: "temurin", Product: "eclipse-temurin", Match: func(purl string) (string, bool) {
		p, v, q := splitPURL(purl)
		if p == "generic/oracle/openjdk" && v != "" && strings.Contains(q.Get("repository_url"), "github.com/adoptium/") {
			return v, true
		}
		return "", false
	}},
	pathRule("nodejs", "generic/node", "generic/nodejs"),
	pathRule("python", "generic/python"),
	pathRule("spring-boot", "maven/org.springframework.boot/spring-boot"),
	pathRule("django", "pypi/django"),
}

// MatchEOL returns the endoflife.date product and version for purl, using the
// first rule that matches.
func MatchEOL(purl string) (product, version string, ok bool) {
	for _, r := range eolRules {
		if v, ok := r.Match(purl); ok {
			return r.Product, v, true
		}
	}
	return "", "", false
}

// FindCycle returns the longest cycle that version equals or belongs to
// ("3.15.4" belongs to "3.15", not "3.1").
func FindCycle(version string, cycles []Cycle) (Cycle, bool) {
	var best Cycle
	found := false
	for _, c := range cycles {
		if version != c.Cycle && !strings.HasPrefix(version, c.Cycle+".") {
			continue
		}
		if !found || len(c.Cycle) > len(best.Cycle) {
			best, found = c, true
		}
	}
	return best, found
}

// CycleStatus reports "eol", "supported" or "unknown" for c at time now.
func CycleStatus(c Cycle, now time.Time) string {
	switch c.EOL {
	case "true":
		return "eol"
	case "false":
		return "supported"
	}
	d, err := time.Parse("2006-01-02", c.EOL)
	if err != nil {
		return "unknown"
	}
	if !d.After(now) {
		return "eol"
	}
	return "supported"
}

package main

import (
	"strconv"
	"strings"
)

// Version is the numeric core of a version string plus whatever follows it.
// It is deliberately loose: ecosystems disagree on version syntax (Go
// pseudo-versions, Maven ".Final", PyPI "rc1", Debian revisions), and the
// survey only needs "how many majors/minors/patches behind".
type Version struct {
	Major, Minor, Patch int
	Pre                 string
}

// ParseVersion reads up to three dot-separated numbers after an optional
// leading "v". Missing parts are 0; the rest of the string goes into Pre. It
// fails when no number starts the string.
func ParseVersion(s string) (Version, bool) {
	s = normalizeVersion(s)
	var parts [3]int
	i := 0
	for n := 0; n < 3; n++ {
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i {
			if n == 0 {
				return Version{}, false
			}
			// "1." followed by a non-digit: the dot belongs to Pre.
			i--
			break
		}
		v, err := strconv.Atoi(s[i:j])
		if err != nil {
			return Version{}, false
		}
		parts[n] = v
		i = j
		if n < 2 && i < len(s) && s[i] == '.' {
			i++
			continue
		}
		break
	}
	return Version{parts[0], parts[1], parts[2], s[i:]}, true
}

// normalizeVersion drops the "go" prefix deps.dev uses for the Go standard
// library ("go1.25.5") and a leading "v".
func normalizeVersion(s string) string {
	return strings.TrimPrefix(strings.TrimPrefix(s, "go"), "v")
}

// SameVersion reports whether a and b name the same version, ignoring the
// "go"/"v" prefixes.
func SameVersion(a, b string) bool { return normalizeVersion(a) == normalizeVersion(b) }

// Distance is how far a version is behind another, on the most significant
// part that differs. Ahead means the current version is newer than "latest"
// (deps.dev's default version is not always the highest).
type Distance struct {
	Major, Minor, Patch int
	Ahead               bool
}

// VersionDistance compares current with latest. It returns false when either
// version cannot be parsed.
func VersionDistance(current, latest string) (Distance, bool) {
	c, ok := ParseVersion(current)
	if !ok {
		return Distance{}, false
	}
	l, ok := ParseVersion(latest)
	if !ok {
		return Distance{}, false
	}
	if l.Major == c.Major && l.Minor == c.Minor && l.Patch == c.Patch && !SameVersion(current, latest) {
		// Equal numeric cores with different suffixes (Go pseudo-versions,
		// pre-releases): the core cannot say which is newer.
		return Distance{}, false
	}
	var d Distance
	switch {
	case l.Major != c.Major:
		d.Major = l.Major - c.Major
	case l.Minor != c.Minor:
		d.Minor = l.Minor - c.Minor
	default:
		d.Patch = l.Patch - c.Patch
	}
	if d.Major < 0 || d.Minor < 0 || d.Patch < 0 {
		return Distance{Ahead: true}, true
	}
	return d, true
}

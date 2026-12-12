package main

import "testing"

func TestParseVersion(t *testing.T) {
	tests := []struct {
		in   string
		want Version
		ok   bool
	}{
		{"1.2.3", Version{1, 2, 3, ""}, true},
		{"v1.20", Version{1, 20, 0, ""}, true},
		{"2.0rc1", Version{2, 0, 0, "rc1"}, true},
		{"v0.0.0-20230101000000-abcdef123456", Version{0, 0, 0, "-20230101000000-abcdef123456"}, true},
		{"5.3.1.Final", Version{5, 3, 1, ".Final"}, true},
		{"2.31-13+deb11u5", Version{2, 31, 0, "-13+deb11u5"}, true},
		{"go1.20.14", Version{1, 20, 14, ""}, true}, // deps.dev's Go stdlib versions
		{"latest", Version{}, false},
		{"", Version{}, false},
	}
	for _, tt := range tests {
		got, ok := ParseVersion(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("ParseVersion(%q) = %+v, %v; want %+v, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestSameVersion(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"1.27.3", "go1.27.3", true},
		{"v1.0.0", "1.0.0", true},
		{"1.0.0", "1.0.1", false},
		{"v0.0.0-2023-a", "v0.0.0-2026-b", false},
	}
	for _, tt := range tests {
		if got := SameVersion(tt.a, tt.b); got != tt.want {
			t.Errorf("SameVersion(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestVersionDistance(t *testing.T) {
	tests := []struct {
		current, latest string
		want            Distance
		ok              bool
	}{
		{"1.2.3", "4.0.0", Distance{Major: 3}, true},
		{"1.2.3", "1.5.0", Distance{Minor: 3}, true},
		{"1.2.3", "1.2.9", Distance{Patch: 6}, true},
		{"2.0.0", "1.9.0", Distance{Ahead: true}, true},
		{"1.2.3", "1.2.3", Distance{}, true},
		{"abc", "1.0.0", Distance{}, false},
		{"1.27.3", "go1.25.5", Distance{Ahead: true}, true},
		// Same numeric core, different suffix (two Go pseudo-versions three
		// years apart): the core says nothing about which is newer.
		{"v0.0.0-20230522092633-7947a7587f5b", "v0.0.0-20260311223936-01c5ac21aa25", Distance{}, false},
		{"v0.0.0-20230522092633-7947a7587f5b", "v0.0.0-20230522092633-7947a7587f5b", Distance{}, true},
	}
	for _, tt := range tests {
		got, ok := VersionDistance(tt.current, tt.latest)
		if ok != tt.ok || got != tt.want {
			t.Errorf("VersionDistance(%q, %q) = %+v, %v; want %+v, %v", tt.current, tt.latest, got, ok, tt.want, tt.ok)
		}
	}
}

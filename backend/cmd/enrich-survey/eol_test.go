package main

import (
	"testing"
	"time"
)

func TestMatchEOL(t *testing.T) {
	tests := []struct {
		purl, product, version string
		ok                     bool
	}{
		{"pkg:deb/debian/libc6@2.31-13?arch=amd64&distro=debian-10", "debian", "10", true},
		{"pkg:deb/ubuntu/bash@5.0-6ubuntu1?distro=ubuntu-20.04", "ubuntu", "20.04", true},
		{"pkg:apk/alpine/musl@1.2.2-r7?distro=alpine-3.15.4", "alpine", "3.15.4", true},
		{"pkg:golang/stdlib@go1.20.14", "go", "1.20.14", true},
		{"pkg:golang/stdlib@v1.22.1", "go", "1.22.1", true},
		{"pkg:generic/node@16.20.2", "nodejs", "16.20.2", true},
		{"pkg:generic/python@3.8.18", "python", "3.8.18", true},
		{"pkg:maven/org.springframework.boot/spring-boot@2.7.18", "spring-boot", "2.7.18", true},
		{"pkg:pypi/django@4.2.1", "django", "4.2.1", true},
		{"pkg:npm/lodash@4.17.21", "", "", false},
		// Rows below come from the image corpus (Syft 1.57.2).
		{"pkg:deb/debian/apt@1.8.2.3?arch=amd64&distro=debian-10.13", "debian", "10.13", true},
		{"pkg:generic/go@1.20.14", "go", "1.20.14", true},
		{"pkg:generic/oracle/openjdk@11.0.33.1%2B1?repository_url=https%3A%2F%2Fgithub.com%2Fadoptium%2Fjdk11u.git", "eclipse-temurin", "11.0.33.1+1", true},
		// Same PURL without the Adoptium hint: the vendor segment alone is
		// not trusted, so it stays unmapped.
		{"pkg:generic/oracle/openjdk@11.0.33.1%2B1", "", "", false},
	}
	for _, tt := range tests {
		product, version, ok := MatchEOL(tt.purl)
		if ok != tt.ok || product != tt.product || version != tt.version {
			t.Errorf("MatchEOL(%q) = %q, %q, %v; want %q, %q, %v", tt.purl, product, version, ok, tt.product, tt.version, tt.ok)
		}
	}
}

func TestFindCycle(t *testing.T) {
	alpine := []Cycle{{"3.15", "x"}, {"3.1", "y"}}
	if c, ok := FindCycle("3.15.4", alpine); !ok || c.Cycle != "3.15" {
		t.Errorf("FindCycle(3.15.4) = %+v, %v", c, ok)
	}
	if c, ok := FindCycle("3.1.2", alpine); !ok || c.Cycle != "3.1" {
		t.Errorf("FindCycle(3.1.2) = %+v, %v", c, ok)
	}
	if _, ok := FindCycle("4.0", alpine); ok {
		t.Error("FindCycle(4.0) matched")
	}
	if c, ok := FindCycle("10", []Cycle{{"10", ""}, {"12", ""}}); !ok || c.Cycle != "10" {
		t.Errorf("FindCycle(10) = %+v, %v", c, ok)
	}
}

func TestCycleStatus(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	tests := map[string]string{
		"true":       "eol",
		"2024-06-30": "eol",
		"2028-06-30": "supported",
		"false":      "supported",
		"soon":       "unknown",
	}
	for eol, want := range tests {
		if got := CycleStatus(Cycle{Cycle: "x", EOL: eol}, now); got != want {
			t.Errorf("CycleStatus(eol=%q) = %q, want %q", eol, got, want)
		}
	}
}

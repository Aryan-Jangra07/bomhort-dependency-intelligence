package main

import (
	"sort"
	"sync"
	"time"
)

// Stats records how each source behaved: request count, latency and the
// causes of not-evaluated answers. Cached answers are not requests and are
// not recorded.
type Stats struct {
	mu      sync.Mutex
	sources map[string]*sourceRecord
}

type sourceRecord struct {
	latencies []time.Duration
	causes    map[string]int
}

// SourceStats summarises one source.
type SourceStats struct {
	Requests int            `json:"requests"`
	P50      time.Duration  `json:"p50_ns"`
	P95      time.Duration  `json:"p95_ns"`
	Causes   map[string]int `json:"causes"`
}

// NewStats returns empty stats.
func NewStats() *Stats { return &Stats{sources: map[string]*sourceRecord{}} }

// Record adds one request to source's stats.
func (s *Stats) Record(source string, d time.Duration, o Outcome, cause string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.sources[source]
	if r == nil {
		r = &sourceRecord{causes: map[string]int{}}
		s.sources[source] = r
	}
	r.latencies = append(r.latencies, d)
	if cause != "" {
		r.causes[cause]++
	} else {
		r.causes[string(o)]++
	}
}

// Summary returns per-source request counts, nearest-rank p50/p95 latency and
// outcome/cause counts.
func (s *Stats) Summary() map[string]SourceStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]SourceStats, len(s.sources))
	for name, r := range s.sources {
		l := append([]time.Duration(nil), r.latencies...)
		sort.Slice(l, func(i, j int) bool { return l[i] < l[j] })
		causes := make(map[string]int, len(r.causes))
		for k, v := range r.causes {
			causes[k] = v
		}
		out[name] = SourceStats{Requests: len(l), P50: nearestRank(l, 50), P95: nearestRank(l, 95), Causes: causes}
	}
	return out
}

func nearestRank(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	i := (p*len(sorted)+99)/100 - 1
	if i < 0 {
		i = 0
	}
	return sorted[i]
}

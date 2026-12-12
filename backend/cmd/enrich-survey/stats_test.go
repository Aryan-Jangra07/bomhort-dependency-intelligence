package main

import (
	"testing"
	"time"
)

func TestStatsPercentiles(t *testing.T) {
	s := NewStats()
	for i := 1; i <= 100; i++ {
		s.Record("deps.dev", time.Duration(i)*time.Millisecond, OutcomeOK, "")
	}
	got := s.Summary()["deps.dev"]
	if got.Requests != 100 || got.P50 != 50*time.Millisecond || got.P95 != 95*time.Millisecond {
		t.Errorf("Summary = %+v", got)
	}
}

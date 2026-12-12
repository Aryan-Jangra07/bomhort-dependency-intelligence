package main

import (
	"context"
	"errors"
	"testing"
)

func TestClassifyHTTP(t *testing.T) {
	tests := []struct {
		status    int
		err       error
		want      Outcome
		wantCause string
	}{
		{200, nil, OutcomeOK, ""},
		{404, nil, OutcomeNotFound, ""},
		{429, nil, OutcomeNotEvaluated, "rate-limited"},
		{503, nil, OutcomeNotEvaluated, "server-error"},
		{400, nil, OutcomeNotEvaluated, "http-400"},
		{0, context.DeadlineExceeded, OutcomeNotEvaluated, "timeout"},
		{0, context.Canceled, OutcomeNotEvaluated, "canceled"},
		{0, errors.New("dial"), OutcomeNotEvaluated, "transport"},
	}
	for _, tt := range tests {
		got, cause := ClassifyHTTP(tt.status, tt.err)
		if got != tt.want || cause != tt.wantCause {
			t.Errorf("ClassifyHTTP(%d, %v) = %q, %q; want %q, %q", tt.status, tt.err, got, cause, tt.want, tt.wantCause)
		}
	}
}

func TestOutcomeDefinite(t *testing.T) {
	for _, o := range []Outcome{OutcomeOK, OutcomeNotFound, OutcomeUnsupported, OutcomeUnmapped} {
		if !o.Definite() {
			t.Errorf("%q.Definite() = false, want true", o)
		}
	}
	if OutcomeNotEvaluated.Definite() {
		t.Error("not-evaluated must not be definite")
	}
}

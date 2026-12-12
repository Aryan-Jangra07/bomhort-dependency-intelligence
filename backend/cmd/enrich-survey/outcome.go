package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
)

// Outcome is the result of asking a source about one package. The split that
// matters is definite versus not evaluated: "the source says no" is a fact,
// "the source did not answer" is not, and must never be cached or shown as
// "not covered" (the mistake behind BOMHort issue #481).
type Outcome string

const (
	OutcomeOK           Outcome = "ok"
	OutcomeNotFound     Outcome = "not-found"
	OutcomeUnsupported  Outcome = "unsupported-ecosystem"
	OutcomeUnmapped     Outcome = "unmapped"
	OutcomeNotEvaluated Outcome = "not-evaluated"
)

// Definite reports whether the outcome is an answer that may be cached.
func (o Outcome) Definite() bool { return o != OutcomeNotEvaluated }

// ClassifyHTTP turns an HTTP status or transport error into an outcome and,
// for not-evaluated outcomes, a short cause.
func ClassifyHTTP(status int, err error) (Outcome, string) {
	if err != nil {
		var ne net.Error
		switch {
		case errors.Is(err, context.Canceled):
			return OutcomeNotEvaluated, "canceled"
		case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
			return OutcomeNotEvaluated, "timeout"
		default:
			return OutcomeNotEvaluated, "transport"
		}
	}
	switch {
	case status == http.StatusOK:
		return OutcomeOK, ""
	case status == http.StatusNotFound:
		return OutcomeNotFound, ""
	case status == http.StatusTooManyRequests:
		return OutcomeNotEvaluated, "rate-limited"
	case status >= 500:
		return OutcomeNotEvaluated, "server-error"
	default:
		return OutcomeNotEvaluated, fmt.Sprintf("http-%d", status)
	}
}

package main

import "testing"

func TestEnvFallback(t *testing.T) {
	t.Setenv("SAMPLE_KEY", "")
	got := env("SAMPLE_KEY", "fallback")
	if got != "fallback" {
		t.Fatalf("expected fallback, got %q", got)
	}
}


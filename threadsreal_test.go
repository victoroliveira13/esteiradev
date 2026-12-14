package main

import (
	"os"
	"testing"
)

// Reads a real pull request's open threads; skipped unless ESTEIRA_PR_REPO
// names a checkout with gh logged in.
func TestThreadsAbertasNumPRReal(t *testing.T) {
	dir := os.Getenv("ESTEIRA_PR_REPO")
	if dir == "" {
		t.Skip("ESTEIRA_PR_REPO não definido")
	}
	ts, err := threadsAbertas(t.Context(), dir, os.Getenv("ESTEIRA_GH_USER"), 437)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d threads abertas; primeira: %+v", len(ts), ts[0].Path)
}

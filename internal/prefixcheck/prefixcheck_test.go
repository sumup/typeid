//go:build goexperiment.vetfiles

package prefixcheck_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestAnalyzer(t *testing.T) {
	t.Run("accepts valid prefixes and skips dynamic or unrelated methods", func(t *testing.T) {
		out, err := exec.CommandContext(t.Context(), "go", "test", "./testdata/valid").CombinedOutput()
		if err != nil {
			t.Fatalf("go test: %v\n%s", err, out)
		}
	})
	t.Run("reports each invalid constant prefix once", func(t *testing.T) {
		out, err := exec.CommandContext(t.Context(), "go", "test", "./testdata/invalid").CombinedOutput()
		if err == nil {
			t.Fatal("expected diagnostics")
		}
		if got := strings.Count(string(out), "invalid prefix"); got != 2 {
			t.Errorf("got %d diagnostics for invalid prefix, want 2:\n%s", got, out)
		}
		if got := strings.Count(string(out), "prefix length is 64"); got != 1 {
			t.Errorf("got %d diagnostics for prefix length is 64, want 1:\n%s", got, out)
		}
	})
}

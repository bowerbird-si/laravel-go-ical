package ical_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCoreDependsOnlyOnStdlib(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", `{{range .Deps}}{{println .}}{{end}}`, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list failed: %v\n%s", err, out)
	}
	for _, dep := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if dep == "" {
			continue
		}
		first, _, _ := strings.Cut(dep, "/")
		if strings.Contains(first, ".") {
			t.Errorf("core package must depend only on Go stdlib, found non-stdlib dependency %q", dep)
		}
	}
}

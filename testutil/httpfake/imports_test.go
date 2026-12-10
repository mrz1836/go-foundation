package httpfake_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPackageImportsOnlyTheStandardLibrary proves the package builds from the
// standard library alone, so a test can use it without linking an ORM, a
// database driver, or any other module.
func TestPackageImportsOnlyTheStandardLibrary(t *testing.T) {
	t.Parallel()
	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps",
		"-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(t, err, stderr.String())

	var nonStandard []string
	for pkg := range strings.Lines(string(out)) {
		if pkg = strings.TrimSpace(pkg); pkg != "" {
			nonStandard = append(nonStandard, pkg)
		}
	}
	assert.ElementsMatch(t, []string{"github.com/mrz1836/go-foundation/testutil/httpfake"}, nonStandard,
		"the package's dependencies outside the standard library")
}

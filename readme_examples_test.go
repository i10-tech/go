package i10

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func extractGoBlocks(markdown string) []string {
	var blocks []string
	var cur strings.Builder
	inGo := false
	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inGo {
			if trimmed == "```go" {
				inGo = true
				cur.Reset()
			}
			continue
		}
		if trimmed == "```" {
			blocks = append(blocks, cur.String())
			inGo = false
			continue
		}
		cur.WriteString(line)
		cur.WriteByte('\n')
	}
	return blocks
}

func TestREADMEExamplesCompile(t *testing.T) {
	readmeBytes, err := os.ReadFile("README.md")
	require.NoError(t, err)

	blocks := extractGoBlocks(string(readmeBytes))
	require.GreaterOrEqual(t, len(blocks), 4, "expected Go examples in README.md")

	repoRoot, err := filepath.Abs(".")
	require.NoError(t, err)

	tmpDir := t.TempDir()
	goMod := fmt.Sprintf("module readme_examples_check\n\ngo 1.23\n\nrequire github.com/i10-tech/go v0.0.0\n\nreplace github.com/i10-tech/go => %s\n", repoRoot)
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0o600))

	for i, code := range blocks {
		i, code := i, code
		t.Run(fmt.Sprintf("block_%d", i+1), func(t *testing.T) {
			subDir := filepath.Join(tmpDir, fmt.Sprintf("ex%d", i+1))
			require.NoError(t, os.MkdirAll(subDir, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(subDir, "main.go"), []byte(code), 0o600))

			cmd := exec.Command("go", "build", "-o", filepath.Join(subDir, "example.bin"), ".")
			cmd.Dir = subDir
			cmd.Env = append(os.Environ(), "GOPROXY=off")
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "README.md Go example #%d failed to compile:\n%s", i+1, string(out))
		})
	}
}

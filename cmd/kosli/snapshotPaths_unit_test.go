package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProcessPathSpecFileReadsExactFile(t *testing.T) {
	dir := t.TempDir()

	ymlPath := filepath.Join(dir, "paths.yml")
	jsonPath := filepath.Join(dir, "paths.json")
	missingTomlPath := filepath.Join(dir, "paths.toml")

	ymlContent := "version: 1\nartifacts:\n  from-yml:\n    path: /tmp/demo/yml-dir\n"
	jsonContent := `{"version":1,"artifacts":{"from-json":{"path":"/tmp/demo/json-dir"}}}`

	require.NoError(t, os.WriteFile(ymlPath, []byte(ymlContent), 0o600))
	require.NoError(t, os.WriteFile(jsonPath, []byte(jsonContent), 0o600))

	t.Run("reads paths.yml even when paths.json exists in same directory", func(t *testing.T) {
		ps, err := processPathSpecFile(ymlPath)
		require.NoError(t, err)
		require.Contains(t, ps.Artifacts, "from-yml")
		require.NotContains(t, ps.Artifacts, "from-json")
	})

	t.Run("reads paths.json when explicitly requested", func(t *testing.T) {
		ps, err := processPathSpecFile(jsonPath)
		require.NoError(t, err)
		require.Contains(t, ps.Artifacts, "from-json")
		require.NotContains(t, ps.Artifacts, "from-yml")
	})

	t.Run("fails when named file does not exist even if sibling with same base name exists", func(t *testing.T) {
		_, err := processPathSpecFile(missingTomlPath)
		require.Error(t, err)
	})
}

package options

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Setenv(EnvGitHubToken, "")
	t.Setenv(EnvOTAKey, "")

	t.Run("reads the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "options.json")
		require.NoError(t, os.WriteFile(path, []byte(`{"github_token":" tok ","ota_key":"k"}`), 0o600))

		o, err := Load(path)
		require.NoError(t, err)
		assert.Equal(t, Options{GitHubToken: "tok", OTAKey: "k"}, o)
	})

	t.Run("missing file is empty", func(t *testing.T) {
		o, err := Load(filepath.Join(t.TempDir(), "nope.json"))
		require.NoError(t, err)
		assert.Equal(t, Options{}, o)
	})

	t.Run("environment overrides", func(t *testing.T) {
		t.Setenv(EnvGitHubToken, "env-tok")

		o, err := Load(filepath.Join(t.TempDir(), "nope.json"))
		require.NoError(t, err)
		assert.Equal(t, "env-tok", o.GitHubToken)
	})

	t.Run("bad json", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "options.json")
		require.NoError(t, os.WriteFile(path, []byte(`{`), 0o600))

		_, err := Load(path)
		assert.Error(t, err)
	})
}

package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLayoutDefinitions(t *testing.T) {
	t.Run("are consistent", func(t *testing.T) {
		require.NotEmpty(t, LayoutDefinitions)

		for version, def := range LayoutDefinitions {
			assert.Equal(t, version, def.Version, "%s: version mismatch", version)
			assert.NotEmpty(t, def.Description, "%s: missing description", version)
			assert.NotEmpty(t, def.Buttons, "%s: no buttons", version)
			assert.ElementsMatch(t, uniq(def.Buttons), def.Buttons, "%s: duplicate buttons", version)
		}
	})

	t.Run("exist for every version constant", func(t *testing.T) {
		for _, v := range []LayoutVersion{V3, V4, V5, V6, V7, V9} {
			assert.Contains(t, LayoutDefinitions, v)
		}
	})
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	out := []string{}

	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}

	return out
}

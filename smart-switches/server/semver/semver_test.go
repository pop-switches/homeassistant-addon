package semver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	valid := map[string]Version{
		"v1.2.3":     {1, 2, 3},
		"1.2.3":      {1, 2, 3},
		" v0.0.23\n": {0, 0, 23},
		"v10.0.0":    {10, 0, 0},
	}
	for in, want := range valid {
		t.Run(in, func(t *testing.T) {
			got, err := Parse(in)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}

	invalid := []string{"", "v", "v1.2", "1.2.3-rc1", "v1.2.3.4", "v1.x.3", "v-1.2.3", "v1..3", "v+1.2.3"}
	for _, in := range invalid {
		t.Run("rejects "+in, func(t *testing.T) {
			_, err := Parse(in)
			assert.Error(t, err)
		})
	}
}

func TestNewer(t *testing.T) {
	tests := map[string]struct {
		latest, installed string
		want              bool
	}{
		"patch bump":          {"v1.2.4", "v1.2.3", true},
		"minor beats patch":   {"v1.3.0", "v1.2.9", true},
		"numeric not lexical": {"v1.10.0", "v1.9.0", true},
		"same":                {"v1.2.3", "v1.2.3", false},
		"older":               {"v1.2.2", "v1.2.3", false},
		"installed unknown":   {"v1.2.3", "v0.0.0", false},
		"installed empty":     {"v1.2.3", "", false},
		"installed malformed": {"v1.2.3", "dev", false},
		"latest unknown":      {"", "v1.2.3", false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, Newer(tc.latest, tc.installed))
		})
	}
}

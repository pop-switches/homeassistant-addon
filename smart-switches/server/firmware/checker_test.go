package firmware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGitHub serves releases/latest and two assets for every firmware repo.
type fakeGitHub struct {
	*httptest.Server

	mu           sync.Mutex
	tag          string
	manifest     []byte
	bundle       []byte
	status       int // overrides releases/latest when set
	rateLimited  bool
	omitManifest bool
	etag         string
	latestHits   int
	bundleHits   int
	authHeaders  []string
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()

	f := &fakeGitHub{tag: "v1.2.3", etag: `"abc"`}
	f.bundle = []byte("tar bytes")
	f.manifest = mustManifest(t, "v1.2.3", f.bundle)

	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)

	return f
}

func mustManifest(t *testing.T, version string, bundle []byte) []byte {
	t.Helper()

	b, err := json.Marshal(Manifest{
		Version:      version,
		Files:        []ManifestFile{{Path: "start.py", Size: 3, SHA256: sha256Hex([]byte("abc"))}},
		BundleSHA256: sha256Hex(bundle),
		ReleasedAt:   "2026-12-17T00:00:00Z",
	})
	require.NoError(t, err)

	return b
}

func (f *fakeGitHub) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.authHeaders = append(f.authHeaders, r.Header.Get("Authorization"))

	var repo, rest string
	fmt.Sscanf(r.URL.Path, "/repos/pop-switches/%s", &rest)
	for i, c := range rest {
		if c == '/' {
			repo, rest = rest[:i], rest[i:]
			break
		}
	}

	switch rest {
	case "/releases/latest":
		f.latestHits++

		if f.rateLimited {
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("X-RateLimit-Reset", "1800000000")
			w.WriteHeader(http.StatusForbidden)
			return
		}

		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}

		if r.Header.Get("If-None-Match") == f.etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		assets := []ghAsset{{Name: "firmware-" + f.tag + ".tar", URL: f.URL + "/repos/pop-switches/" + repo + "/assets/bundle"}}
		if !f.omitManifest {
			assets = append(assets, ghAsset{Name: "manifest.json", URL: f.URL + "/repos/pop-switches/" + repo + "/assets/manifest"})
		}

		w.Header().Set("ETag", f.etag)
		json.NewEncoder(w).Encode(ghRelease{
			TagName: f.tag, HTMLURL: "https://example.com/" + repo, PublishedAt: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC),
			Assets: assets,
		})
	case "/assets/manifest":
		w.Write(f.manifest)
	case "/assets/bundle":
		f.bundleHits++
		w.Write(f.bundle)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func newTestChecker(t *testing.T, f *fakeGitHub, dir string) *Checker {
	t.Helper()

	c := NewChecker(dir, func() string { return "tok" })
	c.BaseURL = f.URL
	c.Now = func() time.Time { return time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC) }

	return c
}

func TestRepoForLayout(t *testing.T) {
	assert.Equal(t, RepoCurrent, RepoForLayout("v8"))
	assert.Equal(t, RepoCurrent, RepoForLayout(" V8 "))
	assert.Equal(t, RepoLegacy, RepoForLayout("v4"))
	assert.Equal(t, RepoLegacy, RepoForLayout(""))
}

func TestChecker(t *testing.T) {
	ctx := context.Background()

	t.Run("finds a new release for every repo", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())

		c.Check(ctx)

		statuses := c.Statuses()
		require.Len(t, statuses, 2)
		for _, st := range statuses {
			require.NotNil(t, st.Release, st.Repo)
			assert.Equal(t, "v1.2.3", st.Release.Version)
			assert.Equal(t, "firmware-v1.2.3.tar", st.Release.BundleName)
			assert.Empty(t, st.LastError)
			assert.NotNil(t, st.CheckedAt)
		}
		assert.Contains(t, f.authHeaders, "Bearer tok")
	})

	t.Run("304 keeps the cached release", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())
		c.Check(ctx)

		f.manifest = []byte("would fail to parse")
		c.Check(ctx)

		rel, ok := c.Latest(RepoCurrent)
		require.True(t, ok)
		assert.Equal(t, "v1.2.3", rel.Version)
		assert.Empty(t, c.Statuses()[0].LastError)
	})

	t.Run("cache survives a restart", func(t *testing.T) {
		f := newFakeGitHub(t)
		dir := t.TempDir()
		newTestChecker(t, f, dir).Check(ctx)

		c := newTestChecker(t, f, dir)
		rel, ok := c.Latest(RepoLegacy)
		require.True(t, ok)
		assert.Equal(t, "v1.2.3", rel.Version)

		_, err := os.Stat(filepath.Join(dir, RepoLegacy, "manifest.json"))
		assert.NoError(t, err)

		// The cached ETag is sent, so nothing is downloaded again
		c.Check(ctx)
		assert.Equal(t, 4, f.latestHits)
	})

	t.Run("rate limit is reported, not fatal", func(t *testing.T) {
		f := newFakeGitHub(t)
		f.rateLimited = true
		c := newTestChecker(t, f, t.TempDir())

		c.Check(ctx)

		st := c.Statuses()[0]
		assert.Nil(t, st.Release)
		assert.Contains(t, st.LastError, "rate limit")
		assert.NotNil(t, st.LastErrorAt)
	})

	t.Run("an error keeps the last good release", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())
		c.Check(ctx)

		f.status = http.StatusInternalServerError
		c.Check(ctx)

		st := c.Statuses()[0]
		require.NotNil(t, st.Release)
		assert.Contains(t, st.LastError, "500")
	})

	errorCases := map[string]struct {
		setup func(f *fakeGitHub)
		want  string
	}{
		"missing manifest asset": {setup: func(f *fakeGitHub) { f.omitManifest = true }, want: "no manifest.json"},
		"malformed tag":          {setup: func(f *fakeGitHub) { f.tag = "nightly" }, want: "tag"},
		"manifest for another version": {
			setup: func(f *fakeGitHub) { f.manifest = mustManifest(t, "v1.2.2", f.bundle) },
			want:  "does not match",
		},
		"no releases": {setup: func(f *fakeGitHub) { f.status = http.StatusNotFound }, want: "no release"},
	}
	for name, tc := range errorCases {
		t.Run(name, func(t *testing.T) {
			f := newFakeGitHub(t)
			tc.setup(f)
			c := newTestChecker(t, f, t.TempDir())

			c.Check(ctx)

			st := c.Statuses()[0]
			assert.Nil(t, st.Release)
			assert.Contains(t, st.LastError, tc.want)
		})
	}

	t.Run("bundle is verified and cached", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())
		c.Check(ctx)

		rel, b, err := c.Bundle(ctx, RepoCurrent)
		require.NoError(t, err)
		assert.Equal(t, "v1.2.3", rel.Version)
		assert.Equal(t, f.bundle, b)

		_, _, err = c.Bundle(ctx, RepoCurrent)
		require.NoError(t, err)
		assert.Equal(t, 1, f.bundleHits)
	})

	t.Run("bundle with a bad checksum is refused", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())
		c.Check(ctx)
		f.bundle = []byte("tampered")

		_, _, err := c.Bundle(ctx, RepoCurrent)
		assert.ErrorContains(t, err, "does not match")
	})

	t.Run("bundle before any release is known", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())

		_, _, err := c.Bundle(ctx, RepoCurrent)
		assert.ErrorContains(t, err, "no known release")
	})

	t.Run("Run stops when the context is cancelled", func(t *testing.T) {
		f := newFakeGitHub(t)
		c := newTestChecker(t, f, t.TempDir())
		ctx, cancel := context.WithCancel(ctx)

		done := make(chan struct{})
		go func() {
			c.Run(ctx, time.Hour)
			close(done)
		}()

		require.Eventually(t, func() bool {
			_, ok := c.Latest(RepoLegacy)
			return ok
		}, 5*time.Second, 10*time.Millisecond)
		cancel()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not stop")
		}
	})
}

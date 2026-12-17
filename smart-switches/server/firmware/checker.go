package firmware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pop-switches/homeassistant-addon/smart-switches/semver"
)

const (
	DefaultBaseURL  = "https://api.github.com"
	DefaultInterval = 6 * time.Hour

	manifestAsset = "manifest.json"

	// Bounds on what is read from GitHub, so a bad response can't exhaust memory
	maxJSONBytes   = 1 << 20
	maxBundleBytes = 16 << 20
)

// Checker reads the latest release of every firmware repo from GitHub. It
// caches each release and its manifest under Dir/<repo>/ so the add-on knows
// them across restarts, and caches the latest bundle next to them.
type Checker struct {
	// BaseURL is the GitHub API root; tests point it at a fake server.
	BaseURL string
	// Token returns an optional GitHub token, read on every request.
	Token func() string
	// Dir is the cache directory (e.g. /data/firmware).
	Dir string

	HTTP *http.Client
	Now  func() time.Time

	mu    sync.Mutex
	repos map[string]*repoState
	// checking serializes Check, so two callers don't race on the same repo
	checking sync.Mutex
}

var _ Source = (*Checker)(nil)

type repoState struct {
	release     *Release
	etag        string
	checkedAt   *time.Time
	lastError   string
	lastErrorAt *time.Time
}

// cachedRelease is the on-disk form of a repo's state.
type cachedRelease struct {
	ETag    string   `json:"etag"`
	Release *Release `json:"release"`
}

// NewChecker returns a Checker that loads any cached releases from dir.
func NewChecker(dir string, token func() string) *Checker {
	c := &Checker{
		BaseURL: DefaultBaseURL,
		Token:   token,
		Dir:     dir,
		HTTP:    &http.Client{Timeout: 60 * time.Second},
		Now:     time.Now,
	}

	c.loadCache()

	return c
}

func (c *Checker) now() time.Time {
	if c.Now == nil {
		return time.Now().UTC()
	}

	return c.Now().UTC()
}

func (c *Checker) state(repo string) *repoState {
	if c.repos == nil {
		c.repos = map[string]*repoState{}
	}

	st, ok := c.repos[repo]
	if !ok {
		st = &repoState{}
		c.repos[repo] = st
	}

	return st
}

func (c *Checker) loadCache() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, repo := range Repos {
		b, err := os.ReadFile(filepath.Join(c.Dir, repo, "release.json"))
		if err != nil {
			continue
		}

		var cached cachedRelease
		if json.Unmarshal(b, &cached) != nil || cached.Release == nil {
			continue
		}

		st := c.state(repo)
		st.release = cached.Release
		st.etag = cached.ETag
	}
}

// Run checks now and then every interval until ctx is done.
func (c *Checker) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		c.Check(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (c *Checker) Check(ctx context.Context) {
	c.checking.Lock()
	defer c.checking.Unlock()

	for _, repo := range Repos {
		release, etag, err := c.fetchLatest(ctx, repo)
		now := c.now()

		c.mu.Lock()
		st := c.state(repo)
		st.checkedAt = &now

		switch {
		case err != nil:
			st.lastError = err.Error()
			st.lastErrorAt = &now
		case release == nil:
			// 304: the cached release is still the latest
			st.lastError = ""
			st.lastErrorAt = nil
		default:
			st.release = release
			st.etag = etag
			st.lastError = ""
			st.lastErrorAt = nil
		}
		c.mu.Unlock()

		if err != nil {
			fmt.Printf("Firmware check for %s failed: %v\n", repo, err)
			continue
		}

		if release != nil {
			if err := c.saveCache(repo, release, etag); err != nil {
				fmt.Printf("Failed to cache %s release: %v\n", repo, err)
			}
		}
	}
}

func (c *Checker) Statuses() []Status {
	c.mu.Lock()
	defer c.mu.Unlock()

	statuses := make([]Status, 0, len(Repos))

	for _, repo := range Repos {
		st := c.state(repo)
		statuses = append(statuses, Status{
			Repo:        repo,
			Release:     st.release,
			CheckedAt:   st.checkedAt,
			LastError:   st.lastError,
			LastErrorAt: st.lastErrorAt,
		})
	}

	return statuses
}

func (c *Checker) Latest(repo string) (*Release, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	st := c.state(repo)

	return st.release, st.release != nil
}

func (c *Checker) Bundle(ctx context.Context, repo string) (*Release, []byte, error) {
	release, ok := c.Latest(repo)
	if !ok {
		return nil, nil, fmt.Errorf("no known release of %s", repo)
	}

	path := filepath.Join(c.Dir, repo, release.BundleName)

	if b, err := os.ReadFile(path); err == nil && sha256Hex(b) == release.Manifest.BundleSHA256 {
		return release, b, nil
	}

	b, err := c.download(ctx, release.BundleURL, maxBundleBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("download %s: %w", release.BundleName, err)
	}

	if got := sha256Hex(b); got != release.Manifest.BundleSHA256 {
		return nil, nil, fmt.Errorf("%s: sha256 %s does not match manifest %s",
			release.BundleName, got, release.Manifest.BundleSHA256)
	}

	if err := c.saveBundle(repo, release.BundleName, b); err != nil {
		// The bundle is verified and in memory; caching is best-effort
		fmt.Printf("Failed to cache %s: %v\n", release.BundleName, err)
	}

	return release, b, nil
}

// ---- GitHub ----

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type ghRelease struct {
	TagName     string    `json:"tag_name"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Assets      []ghAsset `json:"assets"`
}

func (c *Checker) newRequest(ctx context.Context, url, accept string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", accept)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "smart-switches-addon")

	if c.Token != nil {
		if token := strings.TrimSpace(c.Token()); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}

	return req, nil
}

// fetchLatest returns the latest release of repo with its manifest, or a nil
// release if it has not changed since the cached ETag.
func (c *Checker) fetchLatest(ctx context.Context, repo string) (*Release, string, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/releases/latest", strings.TrimRight(c.BaseURL, "/"), Owner, repo)

	req, err := c.newRequest(ctx, url, "application/vnd.github+json")
	if err != nil {
		return nil, "", err
	}

	c.mu.Lock()
	st := c.state(repo)
	if st.release != nil && st.etag != "" {
		req.Header.Set("If-None-Match", st.etag)
	}
	c.mu.Unlock()

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotModified:
		return nil, "", nil
	case http.StatusNotFound:
		return nil, "", errors.New("no release found (or the repo is private and no GitHub token is set)")
	case http.StatusForbidden, http.StatusTooManyRequests:
		if resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.StatusCode == http.StatusTooManyRequests {
			return nil, "", fmt.Errorf("GitHub rate limit reached (resets at %s); set a GitHub token to raise it",
				resetTime(resp.Header.Get("X-RateLimit-Reset")))
		}

		return nil, "", fmt.Errorf("GitHub refused access: %s", resp.Status)
	default:
		return nil, "", fmt.Errorf("GitHub returned %s", resp.Status)
	}

	var gh ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJSONBytes)).Decode(&gh); err != nil {
		return nil, "", fmt.Errorf("decode release: %w", err)
	}

	release, err := c.toRelease(ctx, repo, gh)
	if err != nil {
		return nil, "", err
	}

	return release, resp.Header.Get("ETag"), nil
}

func (c *Checker) toRelease(ctx context.Context, repo string, gh ghRelease) (*Release, error) {
	v, err := semver.Parse(gh.TagName)
	if err != nil {
		return nil, fmt.Errorf("latest release tag: %w", err)
	}

	tag := v.String()
	bundleName := "firmware-" + tag + ".tar"

	var manifestURL, bundleURL string

	for _, a := range gh.Assets {
		switch a.Name {
		case manifestAsset:
			manifestURL = a.URL
		case bundleName:
			bundleURL = a.URL
		}
	}

	if manifestURL == "" {
		return nil, fmt.Errorf("release %s has no %s asset", tag, manifestAsset)
	}

	if bundleURL == "" {
		return nil, fmt.Errorf("release %s has no %s asset", tag, bundleName)
	}

	b, err := c.download(ctx, manifestURL, maxJSONBytes)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", manifestAsset, err)
	}

	var manifest Manifest
	if err := json.Unmarshal(b, &manifest); err != nil {
		return nil, fmt.Errorf("decode %s: %w", manifestAsset, err)
	}

	if err := validateManifest(&manifest, tag); err != nil {
		return nil, err
	}

	return &Release{
		Repo:        repo,
		Version:     tag,
		PublishedAt: gh.PublishedAt,
		HTMLURL:     gh.HTMLURL,
		BundleName:  bundleName,
		BundleURL:   bundleURL,
		Manifest:    manifest,
	}, nil
}

func validateManifest(m *Manifest, tag string) error {
	v, err := semver.Parse(m.Version)
	if err != nil || v.String() != tag {
		return fmt.Errorf("manifest version %q does not match release %s", m.Version, tag)
	}

	if len(m.Files) == 0 {
		return errors.New("manifest lists no files")
	}

	if len(m.BundleSHA256) != 64 {
		return errors.New("manifest has no bundle_sha256")
	}

	for _, f := range m.Files {
		if f.Path == "" || len(f.SHA256) != 64 || f.Size < 0 {
			return fmt.Errorf("manifest entry %q is incomplete", f.Path)
		}
	}

	return nil
}

// download fetches a release asset through the API, which also works for
// private repos. GitHub redirects to storage; Go drops the Authorization
// header when the redirect leaves api.github.com.
func (c *Checker) download(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := c.newRequest(ctx, url, "application/octet-stream")
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned %s", resp.Status)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}

	if int64(len(b)) > limit {
		return nil, fmt.Errorf("asset is larger than %d bytes", limit)
	}

	return b, nil
}

// ---- cache ----

func (c *Checker) saveCache(repo string, release *Release, etag string) error {
	dir := filepath.Join(c.Dir, repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	b, err := json.MarshalIndent(cachedRelease{ETag: etag, Release: release}, "", "  ")
	if err != nil {
		return err
	}

	if err := writeFileAtomic(filepath.Join(dir, "release.json"), b); err != nil {
		return err
	}

	m, err := json.MarshalIndent(release.Manifest, "", "  ")
	if err != nil {
		return err
	}

	return writeFileAtomic(filepath.Join(dir, manifestAsset), m)
}

func (c *Checker) saveBundle(repo, name string, b []byte) error {
	dir := filepath.Join(c.Dir, repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	if err := writeFileAtomic(filepath.Join(dir, name), b); err != nil {
		return err
	}

	// Keep only the latest bundle
	old, _ := filepath.Glob(filepath.Join(dir, "firmware-*.tar"))
	for _, p := range old {
		if filepath.Base(p) != name {
			os.Remove(p)
		}
	}

	return nil
}

func writeFileAtomic(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}

	_, werr := io.Copy(tmp, bytes.NewReader(b))
	cerr := tmp.Close()

	if werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		return errors.Join(werr, cerr)
	}

	return os.Rename(tmp.Name(), path)
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func resetTime(unix string) string {
	var sec int64
	if _, err := fmt.Sscan(unix, &sec); err != nil || sec == 0 {
		return "an unknown time"
	}

	return time.Unix(sec, 0).UTC().Format(time.RFC3339)
}

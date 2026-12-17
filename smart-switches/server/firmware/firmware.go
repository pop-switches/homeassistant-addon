// Package firmware finds the latest firmware releases on GitHub and caches
// their manifests and bundles (ARCH-005). It only detects and downloads:
// nothing here installs anything on a device.
package firmware

import (
	"context"
	"strings"
	"time"
)

const (
	// Owner is the GitHub organization of both firmware repos.
	Owner = "pop-switches"

	// RepoCurrent holds the firmware for layout v8.
	RepoCurrent = "firmware"
	// RepoLegacy holds the firmware for every other layout.
	RepoLegacy = "legacy-firmware"
)

// Repos lists every firmware repo the add-on checks.
var Repos = []string{RepoCurrent, RepoLegacy}

// RepoForLayout returns the firmware repo for a device's layout: layout v8
// runs the current firmware and every other layout the legacy firmware.
func RepoForLayout(layout string) string {
	if strings.EqualFold(strings.TrimSpace(layout), "v8") {
		return RepoCurrent
	}

	return RepoLegacy
}

// ManifestFile is one file of a release bundle. Path is relative to app/.
type ManifestFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is a release's manifest.json asset.
type Manifest struct {
	Version      string         `json:"version"`
	Files        []ManifestFile `json:"files"`
	BundleSHA256 string         `json:"bundle_sha256"`
	ReleasedAt   string         `json:"released_at"`
}

// TotalSize is the sum of the sizes of the manifest's files.
func (m *Manifest) TotalSize() int64 {
	var total int64
	for _, f := range m.Files {
		total += f.Size
	}

	return total
}

// Release is the latest release of one repo, with its manifest.
type Release struct {
	Repo        string    `json:"repo"`
	Version     string    `json:"version"`
	PublishedAt time.Time `json:"published_at"`
	HTMLURL     string    `json:"html_url"`

	// BundleName and BundleURL locate the firmware-vX.Y.Z.tar asset. The URL
	// is the API asset URL, which works for private repos with a token.
	BundleName string   `json:"bundle_name"`
	BundleURL  string   `json:"bundle_url"`
	Manifest   Manifest `json:"manifest"`
}

// Status is what the add-on knows about one repo's releases.
type Status struct {
	Repo string
	// Release is nil until a check has succeeded once.
	Release *Release
	// CheckedAt is the time of the last check, successful or not.
	CheckedAt *time.Time
	// LastError is the error of the last check, if it failed.
	LastError   string
	LastErrorAt *time.Time
}

// Source is what the rest of the add-on needs from the release checker.
type Source interface {
	// Check asks GitHub for the latest release of every repo now.
	Check(ctx context.Context)

	// Statuses returns the state of every repo, in the order of Repos.
	Statuses() []Status

	// Latest returns the latest known release of repo, if any.
	Latest(repo string) (*Release, bool)

	// Bundle returns the latest release of repo and its bundle, downloading
	// it if it is not cached. The bundle's sha256 matches the manifest.
	Bundle(ctx context.Context, repo string) (*Release, []byte, error)
}

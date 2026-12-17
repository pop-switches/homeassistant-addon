// Package options reads the add-on's user options, which Home Assistant
// writes to /data/options.json from the schema in config.yml.
package options

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Environment overrides for local development
const (
	EnvGitHubToken = "SMART_SWITCHES_GITHUB_TOKEN"
	EnvOTAKey      = "SMART_SWITCHES_OTA_KEY"
)

type Options struct {
	// GitHubToken is optional. It raises GitHub's rate limit and is needed
	// while the firmware repos are private.
	GitHubToken string `json:"github_token"`
	// OTAKey is sent as X-OTA-Key to devices. It must match "ota-key" in each
	// device's config.json; empty sends none.
	OTAKey string `json:"ota_key"`
}

// Load reads path. A missing file gives empty options. EnvGitHubToken and
// EnvOTAKey in the environment override the file, for local development.
func Load(path string) (Options, error) {
	var o Options

	b, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return o, err
	default:
		if err := json.Unmarshal(b, &o); err != nil {
			return o, err
		}
	}

	if v := os.Getenv(EnvGitHubToken); v != "" {
		o.GitHubToken = v
	}

	if v := os.Getenv(EnvOTAKey); v != "" {
		o.OTAKey = v
	}

	o.GitHubToken = strings.TrimSpace(o.GitHubToken)
	o.OTAKey = strings.TrimSpace(o.OTAKey)

	return o, nil
}

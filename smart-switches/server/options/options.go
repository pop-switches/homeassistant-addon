// Package options reads the add-on's user options, which Home Assistant
// writes to /data/options.json from the schema in config.yml.
package options

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// EnvGitHubToken overrides the option for local development.
const EnvGitHubToken = "SMART_SWITCHES_GITHUB_TOKEN"

type Options struct {
	// GitHubToken is optional. It raises GitHub's rate limit and is needed
	// while the firmware repos are private.
	GitHubToken string `json:"github_token"`
}

// Load reads path. A missing file gives empty options. EnvGitHubToken in the
// environment overrides the file, for local development.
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

	o.GitHubToken = strings.TrimSpace(o.GitHubToken)

	return o, nil
}

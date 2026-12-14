package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

// BackupSuffix is appended to a legacy JSON file once it has been imported.
const BackupSuffix = ".migrated.bak"

// ImportLegacyJSON performs the one-time migration from the old JSON config
// files. It does nothing if the database already holds switches, or if none of
// the candidate files exist. The first existing candidate is imported in a
// single transaction and then renamed to <path>.migrated.bak (never deleted).
//
// A file that cannot be parsed is an error and is left untouched.
func (s *SQLite) ImportLegacyJSON(ctx context.Context, candidates ...string) (importedFrom string, err error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM switches`).Scan(&count); err != nil {
		return "", err
	}

	if count > 0 {
		return "", nil
	}

	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}

		if err != nil {
			return "", err
		}

		cfg, err := ParseLegacyJSON(data)
		if err != nil {
			return "", fmt.Errorf("parse legacy config %q: %w", path, err)
		}

		if err := s.ReplaceConfig(ctx, cfg); err != nil {
			return "", fmt.Errorf("import legacy config %q: %w", path, err)
		}

		if err := os.Rename(path, path+BackupSuffix); err != nil {
			return path, fmt.Errorf("imported %q but failed to rename it: %w", path, err)
		}

		return path, nil
	}

	return "", nil
}

// ParseLegacyJSON decodes a legacy config file. Besides the current format it
// accepts the v1 format, where a layout is a flat map of button key to command
// string, and ignores null buttons.
func ParseLegacyJSON(data []byte) (*config.Config, error) {
	var raw struct {
		Switches map[string]struct {
			Layouts map[string]json.RawMessage `json:"layouts"`
		} `json:"switches"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	cfg := config.NewDefaultConfig()

	for name, sw := range raw.Switches {
		out := model.Switch{Layouts: map[model.LayoutVersion]model.LayoutInstance{}}

		for version, rawLayout := range sw.Layouts {
			if bytes.Equal(bytes.TrimSpace(rawLayout), []byte("null")) {
				continue
			}

			fields := map[string]json.RawMessage{}
			if err := json.Unmarshal(rawLayout, &fields); err != nil {
				return nil, fmt.Errorf("switch %q layout %q: %w", name, version, err)
			}

			layout := model.LayoutInstance{
				Version: model.LayoutVersion(version),
				Buttons: map[string]model.Command{},
			}

			if _, current := fields["buttons"]; current {
				var decoded struct {
					Buttons map[string]*model.Command `json:"buttons"`
					Flipped bool                      `json:"flipped"`
				}

				if err := json.Unmarshal(rawLayout, &decoded); err != nil {
					return nil, fmt.Errorf("switch %q layout %q: %w", name, version, err)
				}

				layout.Flipped = decoded.Flipped

				for key, cmd := range decoded.Buttons {
					if cmd != nil {
						layout.Buttons[key] = *cmd
					}
				}
			} else {
				for key, rawCmd := range fields {
					if strings.EqualFold(key, "version") || strings.EqualFold(key, "flipped") {
						continue
					}

					var cmd model.Command
					if bytes.Equal(bytes.TrimSpace(rawCmd), []byte("null")) {
						continue
					}

					if err := json.Unmarshal(rawCmd, &cmd); err != nil {
						return nil, fmt.Errorf("switch %q layout %q button %q: %w", name, version, key, err)
					}

					layout.Buttons[key] = cmd
				}
			}

			out.Layouts[model.LayoutVersion(version)] = layout
		}

		cfg.Switches[name] = out
	}

	return cfg, nil
}

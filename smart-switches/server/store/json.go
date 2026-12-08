package store

import (
	"context"
	"sync"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/config"
	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

// JSON is a Store backed by the add-on's JSON config file. The whole config is
// held in memory and written back to the file on every ReplaceConfig. All
// methods are safe for concurrent use, and callers always get copies, never the
// store's own maps.
type JSON struct {
	mu  sync.RWMutex
	cfg *config.Config
}

var _ Store = (*JSON)(nil)

// OpenJSON loads the config file, creating it with an empty config if it does
// not exist. A file that cannot be parsed is an error and is left untouched.
func OpenJSON() (*JSON, error) {
	cfg, err := config.FromFile()
	if err != nil {
		return nil, err
	}

	if cfg.Switches == nil {
		cfg.Switches = map[string]model.Switch{}
	}

	return &JSON{cfg: cfg}, nil
}

func (j *JSON) GetConfig(ctx context.Context) (*config.Config, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	return copyConfig(j.cfg), nil
}

func (j *JSON) ReplaceConfig(ctx context.Context, cfg *config.Config) error {
	next := copyConfig(cfg)

	j.mu.Lock()
	defer j.mu.Unlock()

	// Write first, so a failed write leaves the in-memory config untouched.
	if err := next.WriteFile(); err != nil {
		return err
	}

	j.cfg = next

	return nil
}

func (j *JSON) GetSwitchLayout(ctx context.Context, switchName string, version model.LayoutVersion) (*model.LayoutInstance, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	return j.layout(switchName, version)
}

func (j *JSON) GetCommand(ctx context.Context, switchName string, version model.LayoutVersion, key string) (*model.Command, error) {
	j.mu.RLock()
	defer j.mu.RUnlock()

	layout, err := j.layout(switchName, version)
	if err != nil {
		return nil, err
	}

	cmd, ok := layout.Buttons[key]
	if !ok {
		return nil, ErrCommandNotFound
	}

	return &cmd, nil
}

func (j *JSON) Close() error { return nil }

// layout returns a copy of a layout. The caller must hold j.mu.
func (j *JSON) layout(switchName string, version model.LayoutVersion) (*model.LayoutInstance, error) {
	sw, ok := j.cfg.Switches[switchName]
	if !ok {
		return nil, ErrSwitchNotFound
	}

	layout, ok := sw.Layouts[version]
	if !ok {
		return nil, ErrLayoutNotFound
	}

	copied := copyLayout(layout)

	return &copied, nil
}

func copyConfig(cfg *config.Config) *config.Config {
	out := &config.Config{Switches: make(map[string]model.Switch, len(cfg.Switches))}

	for name, sw := range cfg.Switches {
		layouts := make(map[model.LayoutVersion]model.LayoutInstance, len(sw.Layouts))
		for version, layout := range sw.Layouts {
			layouts[version] = copyLayout(layout)
		}

		out.Switches[name] = model.Switch{Layouts: layouts}
	}

	return out
}

func copyLayout(layout model.LayoutInstance) model.LayoutInstance {
	out := layout
	out.Buttons = make(map[string]model.Command, len(layout.Buttons))

	for key, cmd := range layout.Buttons {
		cmd.Color = append([]int(nil), cmd.Color...)
		out.Buttons[key] = cmd
	}

	return out
}

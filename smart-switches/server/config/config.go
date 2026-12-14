package config

import (
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

// Config is the API representation of all configured switches. It is persisted
// by the store package.
type Config struct {
	Switches map[string]model.Switch `json:"switches"`
}

func NewDefaultConfig() *Config {
	return &Config{
		Switches: map[string]model.Switch{},
	}
}

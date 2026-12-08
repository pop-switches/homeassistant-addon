package model

import (
	"bytes"
	"encoding/json"
	"strings"
)

type commandMatcher interface {
	MatchesKey(key string) (command Command, ok bool)
}

type Command struct {
	Cmd   string `json:"cmd"`
	Color []int  `json:"color"`
}

var _ json.Unmarshaler = (*Command)(nil)

func (c *Command) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)

	// Legacy format: a bare JSON string holding the command.
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var cmd string
		if err := json.Unmarshal(trimmed, &cmd); err != nil {
			return err
		}

		c.Cmd = cmd
		c.Color = []int{0, 0, 255}

		return nil
	}

	type base struct {
		Cmd   string `json:"cmd"`
		Color []int  `json:"color"`
	}

	var v base
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}

	// Fix legacy double-encoded cmd strings (e.g., "\"script.name\"" -> "script.name")
	if strings.HasPrefix(v.Cmd, "\"") && strings.HasSuffix(v.Cmd, "\"") && len(v.Cmd) > 1 {
		unescapedCmd := v.Cmd[1 : len(v.Cmd)-1]
		v.Cmd = strings.ReplaceAll(unescapedCmd, "\\\"", "\"")
	}

	c.Cmd = v.Cmd
	c.Color = v.Color

	return nil
}

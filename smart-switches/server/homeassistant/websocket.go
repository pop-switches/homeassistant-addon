package homeassistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const wsTimeout = 10 * time.Second

type wsMessage struct {
	ID          int             `json:"id,omitempty"`
	Type        string          `json:"type"`
	AccessToken string          `json:"access_token,omitempty"`
	Success     bool            `json:"success,omitempty"`
	Result      json.RawMessage `json:"result,omitempty"`
	Error       *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

// wsURL converts the supervisor proxy base URL into the core websocket URL.
func wsURL() string {
	u := strings.Replace(baseURL, "http", "ws", 1)
	return u + "core/websocket"
}

// wsCommand opens a short-lived connection to the Home Assistant websocket
// API, authenticates, sends a single command and returns its result. The
// registry commands are only available over the websocket API, and they are
// called rarely enough that a connection per call keeps things simple.
func (c *apiClient) wsCommand(ctx context.Context, cmdType string) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, wsTimeout)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL(), nil)
	if err != nil {
		return nil, fmt.Errorf("websocket dial: %w", err)
	}
	defer conn.CloseNow()

	// Registry payloads can be large
	conn.SetReadLimit(16 << 20)

	var msg wsMessage
	if err := wsjson.Read(ctx, conn, &msg); err != nil {
		return nil, fmt.Errorf("websocket read: %w", err)
	}

	if msg.Type != "auth_required" {
		return nil, fmt.Errorf("unexpected websocket message %q, wanted auth_required", msg.Type)
	}

	err = wsjson.Write(ctx, conn, wsMessage{Type: "auth", AccessToken: c.cfg.SupervisorToken})
	if err != nil {
		return nil, fmt.Errorf("websocket write: %w", err)
	}

	msg = wsMessage{}
	if err := wsjson.Read(ctx, conn, &msg); err != nil {
		return nil, fmt.Errorf("websocket read: %w", err)
	}

	if msg.Type != "auth_ok" {
		return nil, fmt.Errorf("websocket auth failed: %s %s", msg.Type, msg.Message)
	}

	const id = 1

	err = wsjson.Write(ctx, conn, wsMessage{ID: id, Type: cmdType})
	if err != nil {
		return nil, fmt.Errorf("websocket write: %w", err)
	}

	for {
		msg = wsMessage{}
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			return nil, fmt.Errorf("websocket read: %w", err)
		}

		if msg.Type != "result" || msg.ID != id {
			continue
		}

		if !msg.Success {
			if msg.Error != nil {
				return nil, fmt.Errorf("%s failed: %s (%s)", cmdType, msg.Error.Message, msg.Error.Code)
			}

			return nil, fmt.Errorf("%s failed", cmdType)
		}

		conn.Close(websocket.StatusNormalClosure, "")

		return msg.Result, nil
	}
}

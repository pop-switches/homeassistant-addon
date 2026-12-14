package api

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	wsPath            = "/core/websocket"
	wsListAreasType   = "config/area_registry/list"
	wsConnectionLimit = 5 * time.Minute
)

// MockArea is an area as Home Assistant's area registry returns it (snake_case,
// unlike the add-on's own API).
type MockArea struct {
	AreaID  string   `json:"area_id"`
	Name    string   `json:"name"`
	FloorID *string  `json:"floor_id"`
	Icon    *string  `json:"icon"`
	Aliases []string `json:"aliases"`
}

// wsIncoming is a message from the client: the auth message, then commands.
type wsIncoming struct {
	ID          int    `json:"id"`
	Type        string `json:"type"`
	AccessToken string `json:"access_token"`
}

type wsError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// wsOutgoing is a message to the client. Fields are set per message type; success is always
// sent on results because the client treats a missing one as false.
type wsOutgoing struct {
	ID      int      `json:"id,omitempty"`
	Type    string   `json:"type"`
	Success *bool    `json:"success,omitempty"`
	Result  any      `json:"result,omitempty"`
	Error   *wsError `json:"error,omitempty"`
	Message string   `json:"message,omitempty"`
}

func boolPtr(b bool) *bool { return &b }

// handleWebsocket mocks the small part of Home Assistant's websocket API the add-on uses:
// the auth handshake and the area registry list. It accepts any token. Any other command
// gets a not_found error, as Home Assistant answers for an unknown command.
func (s *MockServer) handleWebsocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has already replied
	}
	defer conn.CloseNow()

	ctx, cancel := context.WithTimeout(r.Context(), wsConnectionLimit)
	defer cancel()

	if err := wsjson.Write(ctx, conn, wsOutgoing{Type: "auth_required"}); err != nil {
		return
	}

	var auth wsIncoming
	if err := wsjson.Read(ctx, conn, &auth); err != nil {
		return
	}

	if auth.Type != "auth" || auth.AccessToken == "" {
		_ = wsjson.Write(ctx, conn, wsOutgoing{Type: "auth_invalid", Message: "Invalid access token or password"})
		return
	}

	if err := wsjson.Write(ctx, conn, wsOutgoing{Type: "auth_ok"}); err != nil {
		return
	}

	for {
		var cmd wsIncoming
		if err := wsjson.Read(ctx, conn, &cmd); err != nil {
			return // the client closed the connection, or the limit passed
		}

		reply := wsOutgoing{ID: cmd.ID, Type: "result"}

		switch cmd.Type {
		case wsListAreasType:
			reply.Success = boolPtr(true)
			reply.Result = s.data.Areas
		default:
			reply.Success = boolPtr(false)
			reply.Error = &wsError{Code: "not_found", Message: "Unknown command."}
		}

		if err := wsjson.Write(ctx, conn, reply); err != nil {
			return
		}
	}
}

package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dial connects to a mock server and returns the connection and a context for the test.
func dial(t *testing.T) (*websocket.Conn, context.Context) {
	t.Helper()

	ts := httptest.NewServer(NewMockServer("0").router)
	t.Cleanup(ts.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(ts.URL, "http")+wsPath, nil)
	require.NoError(t, err)
	t.Cleanup(func() { conn.CloseNow() })

	return conn, ctx
}

func readMsg(t *testing.T, ctx context.Context, conn *websocket.Conn) map[string]any {
	t.Helper()

	var msg map[string]any
	require.NoError(t, wsjson.Read(ctx, conn, &msg))

	return msg
}

// authenticate runs the handshake the add-on's client performs.
func authenticate(t *testing.T, ctx context.Context, conn *websocket.Conn) {
	t.Helper()

	assert.Equal(t, "auth_required", readMsg(t, ctx, conn)["type"])
	require.NoError(t, wsjson.Write(ctx, conn, map[string]any{"type": "auth", "access_token": "mock-token"}))
	assert.Equal(t, "auth_ok", readMsg(t, ctx, conn)["type"])
}

func TestWebsocketAuth(t *testing.T) {
	t.Run("accepts any token", func(t *testing.T) {
		conn, ctx := dial(t)

		authenticate(t, ctx, conn)
	})

	t.Run("rejects a missing token", func(t *testing.T) {
		conn, ctx := dial(t)

		assert.Equal(t, "auth_required", readMsg(t, ctx, conn)["type"])
		require.NoError(t, wsjson.Write(ctx, conn, map[string]any{"type": "auth"}))
		assert.Equal(t, "auth_invalid", readMsg(t, ctx, conn)["type"])
	})
}

func TestWebsocketAreaRegistry(t *testing.T) {
	conn, ctx := dial(t)
	authenticate(t, ctx, conn)

	require.NoError(t, wsjson.Write(ctx, conn, map[string]any{"id": 7, "type": wsListAreasType}))
	msg := readMsg(t, ctx, conn)

	assert.Equal(t, "result", msg["type"])
	assert.EqualValues(t, 7, msg["id"], "the reply carries the command's id")
	assert.Equal(t, true, msg["success"])

	areas, ok := msg["result"].([]any)
	require.True(t, ok, "result is a list")
	require.Len(t, areas, 3)

	first := areas[0].(map[string]any)
	assert.Equal(t, "kitchen", first["area_id"], "uses Home Assistant's snake_case field names")
	assert.Equal(t, "Kitchen", first["name"])
}

func TestWebsocketUnknownCommand(t *testing.T) {
	conn, ctx := dial(t)
	authenticate(t, ctx, conn)

	require.NoError(t, wsjson.Write(ctx, conn, map[string]any{"id": 2, "type": "config/nope"}))
	msg := readMsg(t, ctx, conn)

	assert.Equal(t, false, msg["success"])
	assert.Equal(t, "not_found", msg["error"].(map[string]any)["code"])
}

package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/lucaspopp0/ha-smart-switches/smart-switches/model"
)

func logsBody(switchName string, entries ...map[string]any) map[string]any {
	if entries == nil {
		entries = []map[string]any{}
	}

	return map[string]any{
		"switch":    switchName,
		"version":   "1.2.3",
		"uptime_ms": 10_000,
		"logs":      entries,
	}
}

func logEntry(seq int, msg string) map[string]any {
	return map[string]any{"seq": seq, "t": seq * 1000, "lvl": "info", "msg": msg}
}

func TestPostLogs(t *testing.T) {
	received := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	t.Run("stores entries with estimated times", func(t *testing.T) {
		h := newServerHarness(t)
		h.nowFunc = func() time.Time { return received }
		h.RegisterPostLogs(h.API)

		h.MockStore.EXPECT().
			AppendLogs(mock.Anything, "kitchen", []model.LogEntry{
				{Seq: 1, UptimeMs: 1000, Level: "info", Message: "a", Time: received.Add(-9 * time.Second)},
				{Seq: 2, UptimeMs: 2000, Level: "info", Message: "b", Time: received.Add(-8 * time.Second)},
			}).
			Return(2, nil)

		// Status must be exactly 200: the firmware doesn't accept other 2xx codes
		resp := h.API.Post("/api/logs", logsBody("kitchen", logEntry(1, "a"), logEntry(2, "b")))
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var got PostLogsResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
		assert.Equal(t, 2, got.Accepted)
	})

	t.Run("uses receipt time for entries from before a reboot", func(t *testing.T) {
		h := newServerHarness(t)
		h.nowFunc = func() time.Time { return received }
		h.RegisterPostLogs(h.API)

		// t=50s is ahead of the reported uptime of 10s
		h.MockStore.EXPECT().
			AppendLogs(mock.Anything, "kitchen", []model.LogEntry{
				{Seq: 1, UptimeMs: 50_000, Level: "info", Message: "old", Time: received},
			}).
			Return(1, nil)

		body := logsBody("kitchen", map[string]any{"seq": 1, "t": 50_000, "lvl": "info", "msg": "old"})
		resp := h.API.Post("/api/logs", body)
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	t.Run("accepts an unconfigured switch", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPostLogs(h.API)

		h.MockStore.EXPECT().AppendLogs(mock.Anything, "brand new switch", mock.Anything).Return(1, nil)

		resp := h.API.Post("/api/logs", logsBody("brand new switch", logEntry(1, "hello")))
		assert.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	t.Run("accepts an empty batch", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPostLogs(h.API)

		h.MockStore.EXPECT().AppendLogs(mock.Anything, "kitchen", mock.Anything).Return(0, nil)

		resp := h.API.Post("/api/logs", logsBody("kitchen"))
		assert.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	})

	t.Run("store failure is a 500", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPostLogs(h.API)

		h.MockStore.EXPECT().AppendLogs(mock.Anything, "kitchen", mock.Anything).Return(0, assert.AnError)

		resp := h.API.Post("/api/logs", logsBody("kitchen", logEntry(1, "a")))
		assert.Equal(t, http.StatusInternalServerError, resp.Code, resp.Body.String())
	})

	t.Run("rejects invalid bodies", func(t *testing.T) {
		tooMany := make([]map[string]any, 101)
		for i := range tooMany {
			tooMany[i] = logEntry(i, "x")
		}

		tests := map[string]map[string]any{
			"empty switch":     logsBody("", logEntry(1, "a")),
			"long switch":      logsBody(strings.Repeat("x", 101), logEntry(1, "a")),
			"long message":     logsBody("kitchen", logEntry(1, strings.Repeat("x", 501))),
			"too many entries": logsBody("kitchen", tooMany...),
			"negative uptime":  {"switch": "kitchen", "uptime_ms": -1, "logs": []any{}},
			"missing logs":     {"switch": "kitchen", "uptime_ms": 1},
		}

		for name, body := range tests {
			t.Run(name, func(t *testing.T) {
				h := newServerHarness(t)
				h.RegisterPostLogs(h.API)

				resp := h.API.Post("/api/logs", body)
				assert.Equal(t, http.StatusUnprocessableEntity, resp.Code, resp.Body.String())
			})
		}
	})

	t.Run("rejects an oversized body", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterPostLogs(h.API)

		big := logsBody("kitchen", logEntry(1, strings.Repeat("x", 400)))
		big["version"] = strings.Repeat("v", 20_000)

		resp := h.API.Post("/api/logs", big)
		assert.Equal(t, http.StatusRequestEntityTooLarge, resp.Code, resp.Body.String())
	})
}

func TestGetLogs(t *testing.T) {
	t.Run("returns stored entries", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetLogs(h.API)

		at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		h.MockStore.EXPECT().ListLogs(mock.Anything, "kitchen").Return([]model.LogEntry{
			{Seq: 1, UptimeMs: 1000, Level: "warn", Message: "a", Time: at},
		}, nil)

		resp := h.API.Get("/api/logs?switch=kitchen")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

		var got GetLogsResponseBody
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &got))
		assert.Equal(t, []LogEntry{{Seq: 1, UptimeMs: 1000, Level: "warn", Message: "a", Time: at}}, got.Logs)
	})

	t.Run("no entries serializes as an empty array", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetLogs(h.API)

		h.MockStore.EXPECT().ListLogs(mock.Anything, "nobody").Return(nil, nil)

		resp := h.API.Get("/api/logs?switch=nobody")
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
		assert.Contains(t, resp.Body.String(), `"logs":[]`)
	})

	t.Run("requires a switch", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetLogs(h.API)

		resp := h.API.Get("/api/logs")
		assert.Equal(t, http.StatusUnprocessableEntity, resp.Code, resp.Body.String())
	})

	t.Run("store failure is a 500", func(t *testing.T) {
		h := newServerHarness(t)
		h.RegisterGetLogs(h.API)

		h.MockStore.EXPECT().ListLogs(mock.Anything, "kitchen").Return(nil, assert.AnError)

		resp := h.API.Get("/api/logs?switch=kitchen")
		assert.Equal(t, http.StatusInternalServerError, resp.Code, resp.Body.String())
	})
}

func TestEstimateLogTime(t *testing.T) {
	received := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := map[string]struct {
		reported, entry int64
		want            time.Time
	}{
		"logged just now":        {reported: 10_000, entry: 10_000, want: received},
		"logged earlier":         {reported: 10_000, entry: 4_000, want: received.Add(-6 * time.Second)},
		"ahead means pre-reboot": {reported: 10_000, entry: 10_001, want: received},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, estimateLogTime(received, tc.reported, tc.entry))
		})
	}
}

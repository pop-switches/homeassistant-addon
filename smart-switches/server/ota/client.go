// Package ota pushes a firmware release to one device at a time over the
// device's /ota/* endpoints (ARCH-005) and tracks each update as a job.
package ota

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/pop-switches/homeassistant-addon/smart-switches/firmware"
)

// ChunkSize is the most the add-on sends in one /ota/file request. The
// device refuses more than 2 KB.
const ChunkSize = 2048

// DeviceError is a non-2xx answer from a device.
type DeviceError struct {
	Status  int
	Message string
	// Size is the device's current size of the file, sent with a 409 to
	// /ota/file so the upload can resume from there.
	Size *int64
}

func (e *DeviceError) Error() string {
	return fmt.Sprintf("device returned %d: %s", e.Status, e.Message)
}

// Client speaks the device side of the OTA protocol.
type Client struct {
	HTTP *http.Client
	// Port is the device's HTTP port (80).
	Port int
	// Key returns the X-OTA-Key to send; empty sends none.
	Key func() string
}

func NewClient(key func() string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 15 * time.Second}, Port: 80, Key: key}
}

type BeginRequest struct {
	Version   string                  `json:"version"`
	Files     []firmware.ManifestFile `json:"files"`
	TotalSize int64                   `json:"total_size"`
}

type deviceResponse struct {
	Error string `json:"error"`
	Size  *int64 `json:"size"`
}

func (c *Client) url(ip, path string, query url.Values) string {
	u := url.URL{Scheme: "http", Host: net.JoinHostPort(ip, strconv.Itoa(c.Port)), Path: path}
	if query != nil {
		u.RawQuery = query.Encode()
	}

	return u.String()
}

func (c *Client) do(ctx context.Context, method, url, contentType string, body []byte) (*deviceResponse, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if c.Key != nil {
		if key := c.Key(); key != "" {
			req.Header.Set("X-OTA-Key", key)
		}
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var parsed deviceResponse

	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	_ = json.Unmarshal(b, &parsed)

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := parsed.Error
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}

		return nil, &DeviceError{Status: resp.StatusCode, Message: msg, Size: parsed.Size}
	}

	return &parsed, nil
}

func (c *Client) Begin(ctx context.Context, ip string, req BeginRequest) error {
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}

	_, err = c.do(ctx, http.MethodPost, c.url(ip, "/ota/begin", nil), "application/json", b)

	return err
}

// PutFile sends one chunk and returns the device's new size of the file.
func (c *Client) PutFile(ctx context.Context, ip, path string, offset int64, data []byte) (int64, error) {
	q := url.Values{"path": {path}, "offset": {strconv.FormatInt(offset, 10)}}

	resp, err := c.do(ctx, http.MethodPut, c.url(ip, "/ota/file", q), "application/octet-stream", data)
	if err != nil {
		return 0, err
	}

	if resp.Size == nil {
		return offset + int64(len(data)), nil
	}

	return *resp.Size, nil
}

func (c *Client) Commit(ctx context.Context, ip string) error {
	_, err := c.do(ctx, http.MethodPost, c.url(ip, "/ota/commit", nil), "", nil)
	return err
}

func (c *Client) Abort(ctx context.Context, ip string) error {
	_, err := c.do(ctx, http.MethodPost, c.url(ip, "/ota/abort", nil), "", nil)
	return err
}

package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
)

type PostMetadataRequest struct {
	Body PostMetadataRequestBody
}

type PostMetadataRequestBody struct {
	Switch  string `json:"switch" minLength:"1" example:"living-room" doc:"Name of the switch reporting, as configured on the switch"`
	Version string `json:"version" minLength:"1" example:"v1.2.3" doc:"Firmware version the switch is running"`
	Layout  string `json:"layout,omitempty" example:"v4" doc:"Layout key of the switch"`
	UUID    string `json:"uuid" minLength:"1" example:"e6614103e7a5a437" doc:"Unique id of the device; metadata is stored and looked up by it"`
}

type PostMetadataResponse struct{}

func (s *server) RegisterPostMetadata(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		OperationID:   "metadata",
		Path:          "/api/metadata",
		DefaultStatus: http.StatusOK,
		Summary:       "Report switch metadata",
		Description: "Records the latest metadata reported by a switch. The server stamps the time of the report. " +
			"Metadata is stored per device uuid. The switch does not need to exist in the config.",
		Errors: []int{
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, s.postMetadata)
}

func (s *server) postMetadata(ctx context.Context, req *PostMetadataRequest) (*PostMetadataResponse, error) {
	name := strings.TrimSpace(req.Body.Switch)
	version := strings.TrimSpace(req.Body.Version)
	uuid := config.NormalizeUUID(req.Body.UUID)

	if name == "" {
		return nil, huma.Error422UnprocessableEntity("switch must not be empty")
	}

	if uuid == "" {
		return nil, huma.Error422UnprocessableEntity("uuid must not be empty")
	}

	if version == "" {
		return nil, huma.Error422UnprocessableEntity("version must not be empty")
	}

	err := s.store.UpsertSwitchMetadata(ctx, model.SwitchMetadata{
		SwitchName:      name,
		FirmwareVersion: version,
		Layout:          strings.TrimSpace(req.Body.Layout),
		DeviceUUID:      uuid,
		LastSeen:        s.clock(),
	})
	if err != nil {
		return nil, err
	}

	return &PostMetadataResponse{}, nil
}

// clock returns the current time, using the injectable now func if set.
func (s *server) clock() time.Time {
	if s.now != nil {
		return s.now().UTC()
	}

	return time.Now().UTC()
}

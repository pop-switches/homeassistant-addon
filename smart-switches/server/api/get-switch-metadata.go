package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
)

type GetSwitchMetadataRequest struct {
	UUID string `path:"uuid" example:"E6614103E7A5A437" doc:"Unique id of the device, case-insensitive"`
}

type GetSwitchMetadataResponseBody struct {
	Version  string    `json:"version" example:"v1.2.3" doc:"Firmware version the switch last reported"`
	LastSeen time.Time `json:"lastSeen" doc:"When the server last received a report from the switch"`
}

type GetSwitchMetadataResponse struct {
	Body GetSwitchMetadataResponseBody
}

func (s *server) RegisterGetSwitchMetadata(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-switch-metadata",
		Path:        "/api/switches-v2/{uuid}/metadata",
		Summary:     "Get the latest metadata reported by a switch",
		Errors: []int{
			http.StatusNotFound,
			http.StatusInternalServerError,
		},
	}, s.getSwitchMetadata)
}

func (s *server) getSwitchMetadata(ctx context.Context, req *GetSwitchMetadataRequest) (*GetSwitchMetadataResponse, error) {
	sw, err := s.store.GetSwitch(ctx, req.UUID)
	if errors.Is(err, store.ErrSwitchNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No switch with uuid %q", req.UUID))
	}

	if err != nil {
		return nil, err
	}

	// Reports are stored by the name configured on the switch
	md, err := s.store.GetSwitchMetadata(ctx, sw.Name)
	if errors.Is(err, store.ErrMetadataNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No metadata reported by switch %q", sw.Name))
	}

	if err != nil {
		return nil, err
	}

	// A report that names a different device belongs to another switch with the same name
	if md.DeviceUUID != "" && md.DeviceUUID != config.NormalizeUUID(sw.UUID) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No metadata reported by switch %q", sw.Name))
	}

	return &GetSwitchMetadataResponse{Body: GetSwitchMetadataResponseBody{
		Version:  md.FirmwareVersion,
		LastSeen: md.LastSeen,
	}}, nil
}

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
)

type GetSwitchRequest struct {
	Name          string `path:"name" doc:"Name of the switch"`
	LayoutVersion string `path:"layout-version" doc:"Layout version configured on the switch"`
}

type GetSwitchResponse struct {
	Body model.LayoutInstance
}

func (s *server) RegisterGetSwitch(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-switch",
		Path:        "/api/switches/{name}/{layout-version}",
		Errors: []int{
			http.StatusNotFound,
			http.StatusInternalServerError,
		},
	}, s.getSwitch)
}

func (s *server) getSwitch(ctx context.Context, req *GetSwitchRequest) (*GetSwitchResponse, error) {
	layout, err := s.store.GetSwitchLayout(ctx, req.Name, model.LayoutVersion(req.LayoutVersion))
	if errors.Is(err, store.ErrSwitchNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No switch named %q", req.Name))
	}

	if errors.Is(err, store.ErrLayoutNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("Layout %q not configured for switch %q", req.LayoutVersion, req.Name))
	}

	if err != nil {
		return nil, err
	}

	return &GetSwitchResponse{Body: *layout}, nil
}

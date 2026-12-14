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

type GetSwitchV2Request struct {
	UUID string `path:"uuid" example:"E6614103E7A5A437" doc:"Unique id of the device, case-insensitive"`
}

type GetSwitchV2Response struct {
	Body model.SwitchV2
}

func (s *server) RegisterGetSwitchV2(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "get-switch-v2",
		Path:        "/api/switches-v2/{uuid}",
		Errors: []int{
			http.StatusNotFound,
			http.StatusInternalServerError,
		},
	}, s.getSwitchV2)
}

func (s *server) getSwitchV2(ctx context.Context, req *GetSwitchV2Request) (*GetSwitchV2Response, error) {
	sw, err := s.store.GetSwitch(ctx, req.UUID)
	if errors.Is(err, store.ErrSwitchNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No switch with uuid %q", req.UUID))
	}

	if err != nil {
		return nil, err
	}

	return &GetSwitchV2Response{Body: *sw}, nil
}

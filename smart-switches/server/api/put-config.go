package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/pop-switches/homeassistant-addon/smart-switches/config"
)

type PutConfigRequest struct {
	Body config.Config
}

type PutConfigResponse struct {
	Body config.Config
}

func (s *server) RegisterPutConfig(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodPut,
		OperationID: "put-config",
		Path:        "/api/config",
		Errors: []int{
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, s.putConfig)
}

func (s *server) putConfig(ctx context.Context, req *PutConfigRequest) (*PutConfigResponse, error) {
	err := s.store.ReplaceConfig(ctx, &req.Body)
	if errors.Is(err, config.ErrInvalid) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}

	if err != nil {
		return nil, err
	}

	return &PutConfigResponse{
		Body: req.Body,
	}, nil
}

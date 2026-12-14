package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/pop-switches/homeassistant-addon/smart-switches/model"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
)

type PostPressRequest struct {
	Body PostPressRequestBody
}

type PostPressRequestBody struct {
	Switch string `json:"switch"`
	Key    string `json:"key"`
	Layout string `json:"layout"`
	UUID   string `json:"uuid,omitempty" example:"e6614103e7a5a437" doc:"Unique id of the device that sent the press. Optional; older firmware does not send it"`
}

type PostPressResponse struct {
	Body any
}

func (s *server) RegisterPostPress(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodPost,
		OperationID: "press",
		Path:        "/api/press",
		Errors: []int{
			http.StatusInternalServerError,
		},
	}, s.postPress)
}

func (s *server) postPress(ctx context.Context, req *PostPressRequest) (*PostPressResponse, error) {
	command, err := s.store.GetCommand(ctx, req.Body.Switch, model.LayoutVersion(req.Body.Layout), req.Body.Key)
	if errors.Is(err, store.ErrSwitchNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No switch named %q", req.Body.Switch))
	}

	if errors.Is(err, store.ErrLayoutNotFound) || errors.Is(err, store.ErrCommandNotFound) {
		return nil, huma.Error400BadRequest(err.Error())
	}

	if err != nil {
		return nil, err
	}

	resp, err := s.ha.Execute(command.Cmd)
	if err != nil {
		return nil, err
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &PostPressResponse{
		Body: string(responseBody),
	}, nil
}

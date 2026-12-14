package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/pop-switches/homeassistant-addon/smart-switches/store"
)

type PostPressRequest struct {
	Body PostPressRequestBody
}

type PostPressRequestBody struct {
	Switch string `json:"switch"`
	Key    string `json:"key"`
	Layout string `json:"layout"`
	UUID   string `json:"uuid" minLength:"1" example:"E6614103E7A5A437" doc:"Unique id of the device that sent the press, case-insensitive. Presses are routed by it"`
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
			http.StatusBadRequest,
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, s.postPress)
}

func (s *server) postPress(ctx context.Context, req *PostPressRequest) (*PostPressResponse, error) {
	uuid := strings.TrimSpace(req.Body.UUID)
	if uuid == "" {
		return nil, huma.Error422UnprocessableEntity("uuid must not be empty")
	}

	command, err := s.store.GetCommandByUUID(ctx, uuid, req.Body.Key)
	if errors.Is(err, store.ErrSwitchNotFound) {
		return nil, huma.Error404NotFound(fmt.Sprintf("No switch with uuid %q", uuid))
	}

	if errors.Is(err, store.ErrCommandNotFound) {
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

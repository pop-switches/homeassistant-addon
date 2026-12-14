package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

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
	UUID   string `json:"uuid,omitempty" example:"e6614103e7a5a437" doc:"Unique id of the device that sent the press, case-insensitive. Presses are routed by it. Optional for older firmware, which is routed by switch name and layout instead (deprecated)"`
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
			http.StatusInternalServerError,
		},
	}, s.postPress)
}

func (s *server) postPress(ctx context.Context, req *PostPressRequest) (*PostPressResponse, error) {
	var (
		command *model.Command
		err     error
	)

	if uuid := strings.TrimSpace(req.Body.UUID); uuid != "" {
		command, err = s.store.GetCommandByUUID(ctx, uuid, req.Body.Key)
		if errors.Is(err, store.ErrSwitchNotFound) {
			return nil, huma.Error404NotFound(fmt.Sprintf("No switch with uuid %q", uuid))
		}
	} else {
		// Firmware that predates the uuid field. Deprecated.
		fmt.Printf("Press from %q (%s) has no uuid; resolving by name. Update the firmware.\n", req.Body.Switch, req.Body.Layout)

		command, err = s.store.GetCommandByName(ctx, req.Body.Switch, model.LayoutVersion(req.Body.Layout), req.Body.Key)
		if errors.Is(err, store.ErrSwitchNotFound) {
			return nil, huma.Error404NotFound(fmt.Sprintf("No switch named %q with layout %q", req.Body.Switch, req.Body.Layout))
		}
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

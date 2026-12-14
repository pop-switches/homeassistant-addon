package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/pop-switches/homeassistant-addon/smart-switches/homeassistant"
)

type ListAreasResponse struct {
	Body ListAreasResponseBody
}

type ListAreasResponseBody struct {
	Areas []homeassistant.Area `json:"areas"`
}

func (s *server) RegisterListAreas(api huma.API) {
	huma.Register(api, huma.Operation{
		Method:      http.MethodGet,
		OperationID: "list-areas",
		Path:        "/api/areas",
		Summary:     "List the areas configured in Home Assistant",
		Errors: []int{
			http.StatusInternalServerError,
		},
	}, s.listAreas)
}

func (s *server) listAreas(ctx context.Context, request *struct{}) (*ListAreasResponse, error) {
	areas, err := s.ha.ListAreas(ctx)
	if err != nil {
		return nil, err
	}

	return &ListAreasResponse{
		Body: ListAreasResponseBody{
			Areas: areas,
		},
	}, nil
}

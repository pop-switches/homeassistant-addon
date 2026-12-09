package homeassistant

import (
	"context"
	"encoding/json"
	"fmt"
)

const wsListAreas = "config/area_registry/list"

// Area is a Home Assistant area from the area registry.
type Area struct {
	AreaID  string   `json:"areaId"`
	Name    string   `json:"name"`
	FloorID *string  `json:"floorId,omitempty"`
	Icon    *string  `json:"icon,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
}

// haArea mirrors the snake_case payload Home Assistant sends.
type haArea struct {
	AreaID  string   `json:"area_id"`
	Name    string   `json:"name"`
	FloorID *string  `json:"floor_id"`
	Icon    *string  `json:"icon"`
	Aliases []string `json:"aliases"`
}

func (c *apiClient) ListAreas(ctx context.Context) ([]Area, error) {
	raw, err := c.wsCommand(ctx, wsListAreas)
	if err != nil {
		return nil, err
	}

	var registry []haArea
	if err := json.Unmarshal(raw, &registry); err != nil {
		return nil, fmt.Errorf("decoding areas: %w", err)
	}

	areas := make([]Area, 0, len(registry))
	for _, a := range registry {
		areas = append(areas, Area(a))
	}

	return areas, nil
}

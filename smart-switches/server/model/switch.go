package model

// SwitchV2 is one physical switch: a device identified by its uuid, with a
// unique name, a layout version and the commands bound to its buttons.
type SwitchV2 struct {
	// UUID is the device's unique id, as sent by the firmware (uppercase hex).
	UUID string `json:"uuid" example:"E6614103E7A5A437" doc:"Unique id of the device, uppercase hex"`
	// Name is unique across switches, ignoring case.
	Name          string        `json:"name" minLength:"1" example:"Living room (v9)" doc:"Unique name of the switch"`
	LayoutVersion LayoutVersion `json:"layoutVersion"`
	// AreaID is the Home Assistant area this switch is assigned to, if any.
	AreaID  *string            `json:"areaId,omitempty"`
	Flipped bool               `json:"flipped"`
	Buttons map[string]Command `json:"buttons"`
}

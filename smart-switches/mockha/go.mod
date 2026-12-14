module github.com/pop-switches/homeassistant-addon/smart-switches/mockha

go 1.26

replace github.com/pop-switches/homeassistant-addon/smart-switches => ../server

require (
	github.com/coder/websocket v1.8.16
	github.com/danielgtaylor/huma/v2 v2.34.1
	github.com/go-chi/chi/v5 v5.2.3
	github.com/pop-switches/homeassistant-addon/smart-switches v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.12.1
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect

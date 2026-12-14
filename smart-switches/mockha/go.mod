module github.com/pop-switches/homeassistant-addon/smart-switches/mockha

go 1.26

replace github.com/pop-switches/homeassistant-addon/smart-switches => ../server

require (
	github.com/danielgtaylor/huma/v2 v2.32.0
	github.com/go-chi/chi/v5 v5.2.3
	github.com/pop-switches/homeassistant-addon/smart-switches v0.0.0-00010101000000-000000000000
)

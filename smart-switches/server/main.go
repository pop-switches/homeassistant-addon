package main

import (
	"github.com/pop-switches/homeassistant-addon/smart-switches/api"
)

func main() {
	server := api.NewServer()
	server.Run()
}

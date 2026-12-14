package main

import (
	"pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	cfg := &config{
		registry:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5 * time.Second),
	}
	startRepl(cfg)
}

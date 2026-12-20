package main

import (
	"pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	cfg := &config{
		registry:      getCommands(),
		pokeapiClient: pokeapi.NewClient(5*time.Second, 5*time.Minute),
		caughtPokemon: map[string]pokeapi.Pokemon{},
	}
	startRepl(cfg)
}

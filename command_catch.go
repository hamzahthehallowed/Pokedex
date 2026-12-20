package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("You must provide a Pokemon name")
	}

	pokemonName := args[0]

	pokemon, err := cfg.pokeapiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	randomChance := rand.Intn(pokemon.BaseExperience)

	if randomChance > 40 {
		fmt.Println(pokemon.Name + " escaped!")
	} else {
		fmt.Println(pokemon.Name + " was caught!")
		cfg.caughtPokemon[pokemonName] = pokemon
	}

	return nil
}

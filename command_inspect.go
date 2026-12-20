package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("You must provide a Pokemon name")
	}

	pokemonName := args[0]

	pokemon, ok := cfg.caughtPokemon[pokemonName]

	if !ok {
		fmt.Println("You have not caught that pokemon")
	} else {
		fmt.Println("Name: " + pokemon.Name)
		fmt.Println("Height:", pokemon.Height)
		fmt.Println("Weight:", pokemon.Weight)
		fmt.Println("Stats:")
		for _, item := range pokemon.Stats {
			fmt.Printf("  -%s: %d\n", item.Stat.Name, item.BaseStat)
		}
		fmt.Println("Types:")
		for _, item := range pokemon.Types {
			fmt.Printf("  - %s\n", item.Type.Name)
		}
	}

	return nil
}

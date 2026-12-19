package main

import (
	"fmt"
)

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("You're on the first page!")
		return nil
	}

	list, err := cfg.pokeapiClient.ListLocations(cfg.Previous)
	if err != nil {
		return err
	}

	cfg.Next = list.Next
	cfg.Previous = list.Previous

	for _, m := range list.Results {
		fmt.Println(m.Name)
	}

	return nil
}

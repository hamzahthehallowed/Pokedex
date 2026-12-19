package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	list, err := cfg.pokeapiClient.ListLocations(cfg.Next)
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

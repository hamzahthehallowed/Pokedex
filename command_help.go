package main

import (
	"fmt"
)

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for cmd, command := range getCommands() {
		fmt.Printf("%s: %s\n", cmd, command.description)
	}
	return nil
}

package main

import ("fmt"
		"os"	)

func commandExit(cfg *config,optional string) error{
	fmt.Print("\nClosing the Pokedex... Goodbye!")
	os.Exit(0)
	return fmt.Errorf("0")
}
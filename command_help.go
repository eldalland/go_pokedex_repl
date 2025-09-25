package main

import "fmt"
func commandHelp(cfg *config,optional string)error{
	fmt.Print(`
Welcome to the Pokedex!
Usage:
help:    Displays a help message
exit:    Exit the Pokedex
map:     Get the next page of locations
mapb:    Get the previous page of locations
explore: Lists all of the pokemon found in an area
catch:   Attempts to catch a pokemon
inspect: Displays information about a pokemon you have caught
pokedex: Displays names of all pokemon in your pokedex


`)
	return fmt.Errorf("0")
}
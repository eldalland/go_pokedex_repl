package main

import (
	"time"
	"github.com/eldalland/go_pokedex/internal/pokeapi"

)
func main() {
	// Create client with just timeout
	pokeClient := pokeapi.NewClient(5 * time.Second, time.Minute*5)
	
	// Create separate cache

	
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex: make(map[string]pokeapi.PokemonDataStruct),
	}
	startRepl(cfg)
}

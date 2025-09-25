package main

import "fmt"

func commandExplore(cfg *config, location string) error {
	areaInfoResp, err := cfg.pokeapiClient.PokemonInArea(location)
	if location != ""{
		if err != nil {
			return err
	}
		fmt.Printf("%s",location)
		for _, pokemon := range areaInfoResp.PokemonEncounters {
			fmt.Println(pokemon.Pokemon.Name)
	}
	return nil
}
	return fmt.Errorf("unknown location, please enter hyphenated name or id ")
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/eldalland/go_pokedex/internal/pokeapi"
)

func cleanInput(text string) []string {
	res := strings.Fields(strings.ToLower(text))
	return res
}
func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := words[1:] // Get remaining arguments
		

		command, exists := getCommands()[commandName]
		if exists {
			var argString string
			if len(args) > 0 {
				argString = args[0]  // Use first argument
	
			}
			err := command.callback(cfg, argString)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

type config struct {
	pokeapiClient    pokeapi.Client
	pokedex          map[string]pokeapi.PokemonDataStruct
	nextLocationsURL *string
	prevLocationsURL *string
}
type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandArea,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandAreaPrev,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"explore": {
			name:        "explore",
			description: "Lists all of the pokemon found in an area",
			callback:    commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Attempts to catch a pokemon",
			callback:     commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Displays information about a pokemon you have caught",
			callback:     commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Displays names of all pokemon in your pokedex",
			callback:      commandPokedex,
		},
	}
}

package main
import ("fmt"
		"math/rand")

func commandCatch(c *config, pokemon string) error{
	pokeData, err := c.pokeapiClient.CatchPokemon(pokemon)
	if err != nil{
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...",pokemon)
	catchRate := float64(pokeData.BaseExperience + 10)/float64(pokeData.BaseExperience*5)
	catchVal  := float64(float64(rand.Intn(100)) * (catchRate))
	if catchVal >= 17.6{
		fmt.Printf("\n%s was caught!\n",pokemon)
		c.pokedex[pokemon] = pokeData
	} else {
		fmt.Printf("\n%s escaped!\n", pokemon)
	}
	return nil
}	
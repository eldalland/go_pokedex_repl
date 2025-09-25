package main
import ("fmt")

func commandPokedex(cfg *config, optional string) error{
	if cfg.pokedex != nil{
		fmt.Printf("Your Pokedex:\n")
		for index := range cfg.pokedex{
			fmt.Printf(" - %s\n",cfg.pokedex[index].Name)
		}
		return nil
	}
	return fmt.Errorf("pokedex empty")
}
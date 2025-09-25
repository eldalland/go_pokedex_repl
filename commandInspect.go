package main
import ("fmt")

func commandInspect(cfg *config,pokemon string)error{
	if _, inPokedex := cfg.pokedex[pokemon]; inPokedex{
		fmt.Printf("Name: %s\n",cfg.pokedex[pokemon].Species.Name)
		fmt.Printf("Height: %d\n",cfg.pokedex[pokemon].Height)
		fmt.Printf("Stats:\n")
		for index := range cfg.pokedex[pokemon].Stats{
			fmt.Printf("  -%s: %d\n",cfg.pokedex[pokemon].Stats[index].Stat.Name,cfg.pokedex[pokemon].Stats[index].BaseStat)
		}
		fmt.Printf("Types:\n")
		for index := range cfg.pokedex[pokemon].Types{
			fmt.Printf("  -%s\n", cfg.pokedex[pokemon].Types[index].Type.Name)
		}
		return nil
	} 
		return fmt.Errorf("you have not caught that pokemon")
}
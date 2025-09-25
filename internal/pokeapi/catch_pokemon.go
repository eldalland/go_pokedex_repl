package pokeapi

import ("net/http"
		"io"
		"encoding/json"
		)

func (c *Client) CatchPokemon(pokeName string)(PokemonDataStruct,error){
	url := baseURL + "/pokemon/" + pokeName
	

	if res, inCache := c.cache.Get(url); inCache{
		pokeResData := PokemonDataStruct{}
		err := json.Unmarshal(res,&pokeResData)
		if err != nil{
			return PokemonDataStruct{},err
		}
		return pokeResData, nil
	}

	req, err := http.NewRequest("GET",url,nil)

	if err != nil{
		return PokemonDataStruct{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil{
		return PokemonDataStruct{}, err
	}
	defer res.Body.Close()
	resData, err := io.ReadAll(res.Body)
	if err != nil{
		return PokemonDataStruct{}, err
	}
	pokeResData := PokemonDataStruct{}
	err = json.Unmarshal(resData,&pokeResData)
	if err != nil{
		return PokemonDataStruct{},err
	}
	c.cache.Add(url,resData)
	return pokeResData, nil
}	
package pokeapi

import (
	"encoding/json"

	"io"
	"net/http"
)

func (c *Client) PokemonInArea(areaName string) (locationInfoStruct, error) {
	url := baseURL + "/location-area/" + areaName


	if val, dataInCache := c.cache.Get(url); dataInCache {
		cacheVal := locationInfoStruct{}
		err := json.Unmarshal(val, &cacheVal)
		if err != nil {
			return locationInfoStruct{}, err
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return locationInfoStruct{}, err
	}

	res, err := c.httpClient.Do(req)

	if err != nil {
		return locationInfoStruct{}, err
	}
	defer res.Body.Close()
	resData, err := io.ReadAll(res.Body)
	if err != nil {
		return locationInfoStruct{}, err
	}

	locationInfo := locationInfoStruct{}

	err = json.Unmarshal(resData, &locationInfo)
	if err != nil {
		return locationInfoStruct{}, err
	}
	c.cache.Add(url,resData)
	return locationInfo, nil
}

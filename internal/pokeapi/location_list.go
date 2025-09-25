package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)
func (c *Client) ListLocations(pageURL *string) (LocationDataStruct, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}
	if val, ok := c.cache.Get(url); ok {
		locationsResp := LocationDataStruct{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return LocationDataStruct{}, err
		}

		return locationsResp, nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationDataStruct{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationDataStruct{}, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationDataStruct{}, err
	}

	locationData := LocationDataStruct{}
	err = json.Unmarshal(data, &locationData)
	if err != nil {
		return LocationDataStruct{}, err
	}
	c.cache.Add(url,data)
	return locationData, nil
}

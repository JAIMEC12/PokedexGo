package httapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type location struct {
	Count    int     `json:"count"`
	Next     string  `json:"next"`
	Previous *string `json:"previous"`
	Result   []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func LocationsPoke(PagerURL string) location {
	BaseURL := "https://pokeapi.co/api/v2/location-area"
	if PagerURL != "" {
		BaseURL = PagerURL
	}
	res, err := http.Get(BaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, data)
	}
	if err != nil {
		log.Fatal(err)
	}
	location := location{}
	err = json.Unmarshal(data, &location)
	if err != nil {
		log.Fatal(err)
	}
	return location
}

package main

import (
	"fmt"

	"github.com/JAIMEC12/PokedexGo/internal/httapi"
)

func commandMap(cfg *config) error {
	for _, location := range httapi.LocationsPoke(cfg.locationPager.Next).Result {
		fmt.Println(location.Name)
	}
	cfg.locationPager.Next = httapi.LocationsPoke(cfg.locationPager.Next).Next
	cfg.locationPager.Previous = httapi.LocationsPoke(cfg.locationPager.Next).Previous
	return nil
}

func commandMapb(cfg *config) error {
	for _, location := range httapi.LocationsPoke(*cfg.locationPager.Previous).Result {
		fmt.Println(location.Name)
	}
	cfg.locationPager.Next = httapi.LocationsPoke(cfg.locationPager.Next).Next
	cfg.locationPager.Previous = httapi.LocationsPoke(*cfg.locationPager.Previous).Previous
	return nil
}

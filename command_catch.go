package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {

	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	data, err := cfg.pokeapiClient.GetPokemon(name)

	if err != nil {
		return err
	}

	catchThreshold := 40
	randomRoll := rand.Intn(data.BaseExperience)

	fmt.Println("Throwing a Pokeball at " + data.Name + "...")
	if randomRoll > catchThreshold {
		fmt.Println(data.Name + " escaped!")
	}

	fmt.Println(data.Name + " was caught!")
	fmt.Println("You may now inspect it with the inspect command")

	cfg.caughtPokemon[data.Name] = data

	return nil
}

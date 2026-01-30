package main

import (
	"time"

	"github.com/harunkilic/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(10*time.Second, 5*time.Minute)
	cfg := &config{
		caughtPokemon: map[string]pokeapi.PokemonResponse{},
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}

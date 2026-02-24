package main

import (
	"time"

	"github.com/BellOriba/pokedexGo/internal/pokeapi"
	"github.com/BellOriba/pokedexGo/internal/repl"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &repl.Config{
		CaughtPokemon: map[string]pokeapi.Pokemon{},
		PokeapiClient: pokeClient,
	}

	repl.StartRepl(cfg)
}


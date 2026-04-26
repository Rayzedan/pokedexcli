package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/rayzedan/pokedexcli/internal/repl"
	"github.com/rayzedan/pokedexcli/internal/pokecache"
	"github.com/rayzedan/pokedexcli/internal/model"
	"github.com/rayzedan/pokedexcli/internal/cli"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	config := cli.Config{LastId: 1, Pokedex: make(map[string]model.PokemonStats)}
	cache := pokecache.NewCache(10 * time.Second)
	commands := cli.GetCommands()
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			input := scanner.Text()
			cleanedInput := repl.CleanInput(input)
			if len(cleanedInput) == 0 {
				continue
			}
			val, ok := commands[cleanedInput[0]]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}
			if len(cleanedInput) > 1 {
				config.Args = cleanedInput[1:]
			}
			err := val.Callback(&config, cache)
			if err != nil {
				fmt.Printf("Got error: %v\n", err)
			}
		}
	}
}

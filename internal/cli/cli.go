package cli

import (
	"fmt"
	"github.com/rayzedan/pokedexcli/internal/api"
	"github.com/rayzedan/pokedexcli/internal/model"
	"github.com/rayzedan/pokedexcli/internal/pokecache"
	"math/rand"
	"os"
)

type CliCommand struct {
	name        string
	description string
	Callback    func(config *Config, cache *pokecache.Cache) error
}

type Config struct {
	LastId  int
	Args    []string
	Pokedex map[string]model.PokemonStats
}

func CommandExit(config *Config, cache *pokecache.Cache) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func CommandHelp(config *Config, cache *pokecache.Cache) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Displays the names of 20 location areas in the Pokemon world")
	fmt.Println("nmap: Displays the next names of 20 location areas in the Pokemon world")
	fmt.Println("nmapb: Displays the previos names of 20 location areas in the Pokemon world")
	return nil
}

func CommandMap(config *Config, cache *pokecache.Cache) error {
	cities, err := api.GetCityNames(config.LastId, config.LastId+20, cache)
	if err != nil {
		return err
	}
	for _, c := range cities {
		fmt.Println(c)
	}
	return nil
}

var commands = map[string]CliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		Callback:    CommandExit,
	},
	"help": {
		name:        "help",
		description: "Displays a help message",
		Callback:    CommandHelp,
	},
	"map": {
		name:        "map",
		description: "Displays the names of location areas in the Pokemon world",
		Callback:    CommandMap,
	},
	"nmap": {
		name:        "nmap",
		description: "Displays the names of location areas in the Pokemon world",
		Callback:    CommandNMap,
	},
	"nmapb": {
		name:        "nmapb",
		description: "Displays the names of location areas in the Pokemon world",
		Callback:    CommandNMapB,
	},
	"explore": {
		name:        "explore",
		description: "Find all Pokemons in location",
		Callback:    CommandExplore,
	},
	"catch": {
		name:        "catch",
		description: "Catch the pokemon",
		Callback:    CommandCatch,
	},
	"inspect": {
		name:        "inspect",
		description: "Inspect the pokemon stats",
		Callback:    CommandInspect,
	},
	"pokedex": {
		name:        "pokedex",
		description: "Check your pokedex",
		Callback:    CommandPokedex,
	},
}

func CommandCatch(config *Config, cache *pokecache.Cache) error {
	if len(config.Args) < 1 {
		return fmt.Errorf("Not enough arguments")
	}
	name := config.Args[0]
	_, ok := config.Pokedex[name]
	if ok {
		fmt.Printf("%s was already caught\n", name)
		return nil
	}
	stat, err := api.GetPokemonStats(name, cache)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	dif := stat.BaseExp
	chance := rand.Intn(dif + dif/2)
	if chance > dif {
		fmt.Printf("%s was caught!\n", name)
		config.Pokedex[name] = stat
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
	return nil
}

func CommandInspect(config *Config, cache *pokecache.Cache) error {
	if len(config.Args) < 1 {
		return fmt.Errorf("Not enough arguments")
	}
	name := config.Args[0]
	stat, ok := config.Pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	stat.Print(os.Stdout)
	return nil
}

func CommandExplore(config *Config, cache *pokecache.Cache) error {
	if len(config.Args) < 1 {
		return fmt.Errorf("Not enough arguments")
	}
	pokemons, err := api.GetPokemonFromLocation(config.Args[0], cache)
	if err != nil {
		return err
	}
	for _, p := range pokemons {
		fmt.Printf("- %s\n", p)
	}
	return nil
}

func CommandPokedex(config *Config, cache *pokecache.Cache) error {
	if len(config.Pokedex) < 1 {
		fmt.Println("Your pokedex are empty")
		return nil
	}
	fmt.Println("Your pokedex:")
	for k, _ := range config.Pokedex {
		fmt.Printf("  - %s\n", k)
	}
	return nil
}

func GetCommands() map[string]CliCommand {
	return commands
}

func CommandNMap(config *Config, cache *pokecache.Cache) error {
	last := config.LastId + 20
	cities, err := api.GetCityNames(config.LastId, last, cache)
	if err != nil {
		return err
	}
	config.LastId = last
	for _, c := range cities {
		fmt.Println(c)
	}
	return nil
}

func CommandNMapB(config *Config, cache *pokecache.Cache) error {
	if config.LastId < 21 {
		return fmt.Errorf("Invalid id: %d", config.LastId)
	}
	last := config.LastId - 20
	cities, err := api.GetCityNames(config.LastId, last, cache)
	if err != nil {
		return err
	}
	config.LastId = last
	for _, c := range cities {
		fmt.Println(c)
	}
	return nil
}

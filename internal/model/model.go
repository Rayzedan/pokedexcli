package model

import (
	"io"
	"fmt"
)

type LocationArea struct {
	Name string `json:"name"`
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Name string `json:"name"`
}

type PokemonStats struct {
	Name string `json:"name"`
	BaseExp int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat struct {
			Name string `json:"name"`
		}
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		}
	} `json:"types"`
}

func (ps *PokemonStats) Print(w io.Writer) {
	fmt.Fprintf(w, "Name: %s\n", ps.Name)
	fmt.Fprintf(w, "Height: %d\n", ps.Height)
	fmt.Fprintf(w, "Weight: %d\n", ps.Weight)
	fmt.Fprintf(w, "Stats:\n")
	for _, v := range ps.Stats {
		fmt.Fprintf(w, "  -%s: %v\n", v.Stat.Name, v.BaseStat)
	}
	fmt.Fprintf(w, "Types:\n")
	for _, v := range ps.Types {
		fmt.Fprintf(w, "  - %s\n", v.Type.Name)
	}
}

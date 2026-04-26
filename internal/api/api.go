package api

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"github.com/rayzedan/pokedexcli/internal/model"
	"github.com/rayzedan/pokedexcli/internal/pokecache"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

func GetCityNames(start, end int, c *pokecache.Cache) ([]string, error) {
	if c == nil {
		return nil, fmt.Errorf("Got nil cache")
	}
	step := 1
	count := end - start

	if start > end {
		step = -1
		count = start - end
	}

	cityNames := make([]string, 0, count)
	cityChan := make(chan string, count)
	errCh := make(chan error, count)

	var wg sync.WaitGroup

	getRequest := func(id int) {
		defer wg.Done()

		fullUrl := "https://pokeapi.co/api/v2/location-area/" + strconv.Itoa(id) + "/"
		val, ok := c.Get(fullUrl)
		if ok {
			cityChan <- string(val)
			return
		}

		res, err := http.Get(fullUrl)
		if err != nil {
			errCh <- fmt.Errorf("response failed: %v", err)
			return
		}
		defer res.Body.Close()

		body, err := io.ReadAll(res.Body)
		if err != nil {
			errCh <- fmt.Errorf("read body failed: %v", err)
			return
		}

		if res.StatusCode > 299 {
			errCh <- fmt.Errorf("response failed with status code: %d and body: %s", res.StatusCode, body)
			return
		}

		var resp model.LocationArea
		if err := json.Unmarshal(body, &resp); err != nil {
			errCh <- fmt.Errorf("unmarshal failed: %v", err)
			return
		}
		c.Add(fullUrl, []byte(resp.Name))
		cityChan <- resp.Name
	}

	for id := start; id != end; id += step {
		wg.Add(1)
		go getRequest(id)
	}

	wg.Wait()
	close(cityChan)
	close(errCh)

	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}

	for name := range cityChan {
		cityNames = append(cityNames, name)
	}

	return cityNames, nil
}

func GetPokemonFromLocation(name string, c *pokecache.Cache) ([]string, error) {
	if c == nil {
		return nil, fmt.Errorf("Got nil cache")
	}

	pokemonNames := []string{}

	fullUrl := "https://pokeapi.co/api/v2/location-area/" + name + "/"
	val, ok := c.Get(fullUrl)
	if ok {
		return strings.Split(string(val), ","), nil
	}

	res, err := http.Get(fullUrl)
	if err != nil {
		return nil, fmt.Errorf("response failed: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read body failed: %v", err)
	}

	if res.StatusCode > 299 {
		return nil, fmt.Errorf("response failed with status code: %d and body: %s", res.StatusCode, body)
	}

	var resp model.LocationArea
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %v", err)
	}
	for _, v := range resp.PokemonEncounters {
		pokemonNames = append(pokemonNames, v.Pokemon.Name)
	}
	c.Add(fullUrl, []byte(strings.Join(pokemonNames, ",")))
	return pokemonNames, nil
}

func structToBytes(v *model.PokemonStats) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(v)
	return buf.Bytes(), err
}

func bytesToStruct(data []byte, v *model.PokemonStats) error {
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)
	return dec.Decode(v)
}

func GetPokemonStats(name string, c *pokecache.Cache) (model.PokemonStats, error) {
	if c == nil {
		return model.PokemonStats{}, fmt.Errorf("Got nil cache")
	}

	fullUrl := "https://pokeapi.co/api/v2/pokemon/" + name + "/"
	val, ok := c.Get(fullUrl)
	if ok {
		var stat model.PokemonStats
		err := bytesToStruct(val, &stat)
		if err != nil {
			return stat, fmt.Errorf("Error when decoding struct")
		}
		return stat, nil
	}

	res, err := http.Get(fullUrl)
	if err != nil {
		return model.PokemonStats{}, fmt.Errorf("response failed: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return model.PokemonStats{}, fmt.Errorf("read body failed: %v", err)
	}

	if res.StatusCode > 299 {
		return model.PokemonStats{}, fmt.Errorf("response failed with status code: %d and body: %s", res.StatusCode, body)
	}

	var resp model.PokemonStats

	if err := json.Unmarshal(body, &resp); err != nil {
		return model.PokemonStats{}, fmt.Errorf("unmarshal failed: %v", err)
	}

	b, err := structToBytes(&resp)
	if err != nil {
		return model.PokemonStats{}, fmt.Errorf("Error when encoding struct")
	}
	c.Add(fullUrl, b)
	return resp, nil
}

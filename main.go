package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type Config struct {
	Previous string
	Next     string
	Pokemons map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, string) error
}

func exitCallback(conf *Config, _ string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func helpCallback(conf *Config, _ string) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex`)
	return nil
}

type PokeResponse struct {
	Previous string         `json:"previous"`
	Next     string         `json:"next"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
}

func mapCallback(conf *Config, _ string) error {
	if conf.Next == "" {
		return fmt.Errorf("you are at the last page")
	}

	res, err := http.Get(conf.Next)
	if err != nil {
		return fmt.Errorf("error requesting data %w", err)
	}
	defer res.Body.Close()

	var resPayload PokeResponse
	if err = json.NewDecoder(res.Body).Decode(&resPayload); err != nil {
		return fmt.Errorf("error decoding response %w", err)
	}

	conf.Previous = resPayload.Previous
	conf.Next = resPayload.Next

	for _, area := range resPayload.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func mapbCallback(conf *Config, _ string) error {
	if conf.Previous == "" {
		return fmt.Errorf("you are at the first page")
	}

	res, err := http.Get(conf.Previous)
	if err != nil {
		return fmt.Errorf("error requesting data %w", err)
	}
	defer res.Body.Close()

	var resPayload PokeResponse
	if err = json.NewDecoder(res.Body).Decode(&resPayload); err != nil {
		return fmt.Errorf("error decoding response: %w", err)
	}

	conf.Previous = resPayload.Previous
	conf.Next = resPayload.Next

	for _, area := range resPayload.Results {
		fmt.Println(area.Name)
	}

	return nil
}

type ExploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func exploreCallback(conf *Config, arg string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + arg
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var resPayload ExploreResponse
	if err = json.NewDecoder(res.Body).Decode(&resPayload); err != nil {
		return err
	}

	for _, encounter := range resPayload.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

type Pokemon struct {
	Height int `json:"height"`
	Weigth int `json:"weight"`
	Stats  []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func catchCallback(conf *Config, arg string) error {
	if _, ok := conf.Pokemons[arg]; ok {
		fmt.Printf("%s already caught!\n", arg)
		return nil
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + arg
	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	var resPayload Pokemon
	if err = json.NewDecoder(res.Body).Decode(&resPayload); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", arg)
	fmt.Printf("%s was caught!\n", arg)

	conf.Pokemons[arg] = resPayload

	return nil
}

func inspectCallback(conf *Config, arg string) error {
	pokemon, ok := conf.Pokemons[arg]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", arg)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weigth)
	fmt.Printf("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("\t-%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("\t-%v\n", t.Type.Name)
	}

	return nil
}

func pokedoxCallback(conf *Config, _ string) error {
	if len(conf.Pokemons) == 0 {
		fmt.Println("You haven't caught any pokemons yet.")
		return nil
	}

	for key := range conf.Pokemons {
		fmt.Printf("\t-%v\n", key)
	}

	return nil
}

func main() {
	var text string
	var arg string

	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    exitCallback,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    helpCallback,
		},
		"map": {
			name:        "map",
			description: "Gets the next 20 location areas",
			callback:    mapCallback,
		},
		"mapb": {
			name:        "mapb",
			description: "Gets the previous 20 location areas",
			callback:    mapbCallback,
		},
		"explore": {
			name:        "explore",
			description: "Expolore a location area",
			callback:    exploreCallback,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    catchCallback,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon",
			callback:    inspectCallback,
		},
		"pokedox": {
			name:        "pokedox",
			description: "List all pokemons",
			callback:    pokedoxCallback,
		},
	}

	conf := Config{
		Previous: "",
		Next:     "https://pokeapi.co/api/v2/location-area/",
		Pokemons: map[string]Pokemon{},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedox > ")

		if scanner.Scan() {
			clean := cleanInput(scanner.Text())
			text = clean[0]
			if len(clean) > 1 {
				arg = clean[1]
			}
		}

		if err := scanner.Err(); err != nil {
			log.Fatalf("error reading input %v", err)
		}

		cmd, ok := commands[text]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(&conf, arg)
		if err != nil {
			log.Fatal(err)
		}
	}
}

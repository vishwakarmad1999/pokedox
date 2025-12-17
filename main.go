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
}

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

func exitCallback(conf *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func helpCallback(conf *Config) error {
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

func mapCallback(conf *Config) error {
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

func mapbCallback(conf *Config) error {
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

func main() {
	var text string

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
	}

	conf := Config{
		Previous: "",
		Next:     "https://pokeapi.co/api/v2/location-area/",
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedox > ")

		if scanner.Scan() {
			text = cleanInput(scanner.Text())[0]
		}

		if err := scanner.Err(); err != nil {
			log.Fatalf("error reading input %v", err)
		}

		cmd, ok := commands[text]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(&conf)
		if err != nil {
			log.Fatal(err)
		}
	}
}

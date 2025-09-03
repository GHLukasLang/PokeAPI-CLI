package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "github.com/GHLukasLang/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, *pokecache.Cache, []string) error
}

type ResponseData struct {
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

type LocationArea struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type PokemonInfo struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		//Effort   int `json:"effort"`
		Stat struct {
			Name string `json:"name"`
			//URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

type Config struct {
	Next     *string
	Previous *string
	Pokedex  map[string]PokemonInfo
	Commands map[string]cliCommand
}

func cleanInput(text string) []string {
	text_lower := strings.ToLower(text)
	text_sep := strings.Fields(text_lower)
	return text_sep
}

func commandExit(cfg *Config, cache *pokecache.Cache, args []string) error {

	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, cache *pokecache.Cache, args []string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")

	for _, cmd := range cfg.Commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandMap(cfg *Config, cache *pokecache.Cache, args []string) error {
	//to avoid shadowing, we create one general error variable, to be used on all occasions
	var err error

	//check if its the first time map is used. if it is, use the start-url. Else, take the next one
	var url string
	if cfg.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = *cfg.Next
	}

	//check if we have the data in chache
	var body []byte
	val, ok := cache.Get(url)
	//if yes, assign cached []byte to body
	if ok {
		body = val
		//if not, make the get request, turn the response to []byte, asssign it to body
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("connection error, %w", err)
		}
		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		//cache it for later use
		cache.Add(url, body)
	}

	//proceed with body, either from cache or from a get request
	var responseData ResponseData
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		return fmt.Errorf("error when unmarshalling:%w", err)
	}

	for _, location := range responseData.Results {
		fmt.Println(location.Name)
	}

	// Update config with new pagination URLs
	cfg.Next = &responseData.Next
	cfg.Previous = &responseData.Previous

	return nil
}

func commandMapb(cfg *Config, cache *pokecache.Cache, args []string) error {
	//to avoid shadowing, we create one general error variable, to be used on all occasions
	var err error

	//check for location
	var url string
	if cfg.Previous != nil && *cfg.Previous == "" {
		fmt.Print("you're on the first page\n")
	} else {
		url = *cfg.Previous
	}

	//check if we have the data in chache
	var body []byte
	val, ok := cache.Get(url)
	//if yes, assign cached []byte to body
	if ok {
		body = val
		//if not, make the get request, turn the response to []byte, asssign it to body
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("connection error, %w", err)
		}
		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		//cache it for later use
		cache.Add(url, body)
	}

	var responseData ResponseData
	err = json.Unmarshal(body, &responseData)
	if err != nil {
		return fmt.Errorf("error when unmarshalling:%w", err)
	}

	for _, location := range responseData.Results {
		fmt.Println(location.Name)
	}

	// Update config with new pagination URLs
	cfg.Next = &responseData.Next
	cfg.Previous = &responseData.Previous

	return nil

}

func commandExplore(cfg *Config, cache *pokecache.Cache, args []string) error {
	//to avoid shadowing, we create one general error variable, to be used on all occasions
	var err error

	if len(args) != 1 {
		return fmt.Errorf("usage: explore <area_name>")
	}
	area := args[0]
	fmt.Printf("Exploring %s ...\n", area)
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", area)

	//check if we have the data in chache
	var body []byte
	val, ok := cache.Get(url)
	//if yes, assign cached []byte to body
	if ok {
		body = val
		//if not, make the get request, turn the response to []byte, asssign it to body
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("connection error, %w", err)
		}
		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		//cache it for later use
		cache.Add(url, body)
	}

	var LocationArea LocationArea
	err = json.Unmarshal(body, &LocationArea)
	if err != nil {
		return fmt.Errorf("error when unmarshalling:%w", err)
	}
	fmt.Print("Found Pokemon:\n")
	for _, name := range LocationArea.PokemonEncounters {
		fmt.Println("- " + name.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *Config, cache *pokecache.Cache, args []string) error {
	var err error
	if len(args) != 1 {
		return fmt.Errorf("usage: catch <pokemon_name>")
	}
	name := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", name)

	//check if we have the data in chache
	var body []byte
	val, ok := cache.Get(url)
	//if yes, assign cached []byte to body
	if ok {
		body = val
		//if not, make the get request, turn the response to []byte, asssign it to body
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("connection error, %w", err)
		}
		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}
		//cache it for later use
		cache.Add(url, body)
	}

	var PokemonInfo PokemonInfo
	err = json.Unmarshal(body, &PokemonInfo)
	if err != nil {
		return fmt.Errorf("error when unmarshalling:%w", err)
	}

	//catch it
	//number between 0.0 and 1
	threshold := 0.5
	random_number := rand.Float64()
	fmt.Printf("random_number is: %v\n", random_number)
	baseExperience := float64(PokemonInfo.BaseExperience)
	fmt.Printf("base experience is: %v\n", baseExperience)
	chance := baseExperience/1000.0 + random_number
	fmt.Printf("chance is %v\n", chance)
	if chance < threshold {
		fmt.Printf("%s was caught!\n", name)
		//add to pokedex
		cfg.Pokedex[name] = PokemonInfo
	} else {
		fmt.Printf("%s escaped!\n", name)

	}

	return nil
}

func commandInspect(cfg *Config, cache *pokecache.Cache, args []string) error {
	//var err error
	if len(args) != 1 {
		return fmt.Errorf("usage: inspect <pokemon_name>")
	}
	name := args[0]

	pokeInfo, ok := cfg.Pokedex[name]
	if !ok {
		fmt.Print("you have not caught that pokemon\n")
	} else {
		//fmt.Printf("Stats: %v", pokeInfo.Stats)
		//b, _ := json.MarshalIndent(pokeInfo, "", " ")
		//fmt.Println(string(b))
		fmt.Printf("Name: %v\nHeight: %v\nWeight: %v\n", pokeInfo.Name, pokeInfo.Height, pokeInfo.Weight)
		fmt.Print("Stats:\n")
		for _, stat := range pokeInfo.Stats {
			fmt.Printf("-%v: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Print("Types:\n")
		for _, thing := range pokeInfo.Types {
			fmt.Printf("- %v\n", thing.Type.Name)
		}

	}

	return nil
}

func commandPokedex(cfg *Config, cache *pokecache.Cache, args []string) error {
	fmt.Print("Your Pokedex:\n")
	for _, name := range cfg.Pokedex {
		fmt.Printf("- %v\n", name.Name)
	}
	return nil
}

func main() {
	//create config
	cfg := &Config{
		Next:     nil,
		Previous: nil,
		Pokedex:  make(map[string]PokemonInfo),
	}

	// Create commands map
	commands := map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "gets the first 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "gets the previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "lists all pokemons for a given location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catches the specified pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "lists a caught pokemons info",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "lists all caught pokemons",
			callback:    commandPokedex,
		},
	}

	//add commands to config
	cfg.Commands = commands

	//set up the cache
	duration := 5 * time.Second
	cache := pokecache.NewCache(duration)

	//wait for user input
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			// EOF or error
			break
		}
		if err := scanner.Err(); err != nil {
			fmt.Println("Error during scanning:", err)
			continue
		}

		tokens := cleanInput(scanner.Text())
		if len(tokens) == 0 {
			continue
		}
		cmdName := tokens[0]
		args := tokens[1:]

		cmd, ok := commands[cmdName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if err := cmd.callback(cfg, cache, args); err != nil {
			fmt.Println("Error:", err)
		}
	}
}

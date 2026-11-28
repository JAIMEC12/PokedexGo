package main

func main() {
	cfg := &config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Show the help menu",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Show the map (next 20)",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Show the map (previous 20)",
				callback:    commandMapb,
			},
		},
	}
	startRepl(cfg)
}

package main

func main() {
	cfg := &config{
		registry: getCommands(),
	}
	startRepl(cfg)
}

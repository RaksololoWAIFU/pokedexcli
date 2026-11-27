package main

import (
//"fmt"
)

func main() {
	cfg := &config{
		commands: actions,
	}
	startRepl(cfg)
}

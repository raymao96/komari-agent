package main

import (
	"os"

	"github.com/raymao96/komari-agent/cmd"
)

func main() {
	cmd.Execute()
	os.Exit(0)
}

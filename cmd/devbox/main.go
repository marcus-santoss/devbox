package main

import (
	"io"
	"os"

	"devbox/internal/cli"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	app := cli.New()
	if err := app.Run(args, stdout, stderr); err != nil {
		return 1
	}
	return 0
}

package main

import (
	"context"
	"os"

	"trim-win-go/internal/cli"
)

func main() {
	if len(os.Args) == 1 {
		os.Exit(cli.RunMenu(context.Background(), os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

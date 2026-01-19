package main

import (
	"os"

	"github.com/reggieanim/drift-detector/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

package main

import (
	"fmt"
	"os"

	"wogo.local/settlementexporter/internal/cli"
)

func main() {
	if err := cli.Execute(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

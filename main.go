package main

import (
	"fmt"
	"os"

	"github.com/unfunco/please/cmd"
)

func main() {
	please := cmd.NewDefaultPleaseCommand()
	if err := please.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

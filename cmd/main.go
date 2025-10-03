package main

import (
	"context"
	"fmt"
	"os"

	platformconsole "github.com/newbie007fx/gosca/platform/console"
)

func main() {
	rootCmd := platformconsole.NewRootCommand()

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

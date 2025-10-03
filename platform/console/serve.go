package console

import (
	"github.com/spf13/cobra"

	cmdconsole "github.com/newbie007fx/gosca/cmd/console"
)

// NewServeCommand wires the serve implementation to the CLI.
func NewServeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server",
		RunE:  commandRunE(cmdconsole.Serve),
	}

	return cmd
}

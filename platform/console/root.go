package console

import "github.com/spf13/cobra"

const (
	defaultConfigPath = "config/app.yaml"
	configFlagName    = "config"
)

// NewRootCommand constructs the root console command for the application.
func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "gosca",
		Short:         "gosca application console",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.PersistentFlags().String(configFlagName, defaultConfigPath, "path to application config file")

	cmd.AddCommand(NewServeCommand())

	return cmd
}

// ConfigPathFromCommand extracts the config path flag respecting defaults.
func ConfigPathFromCommand(cmd *cobra.Command) string {
	value, err := cmd.Flags().GetString(configFlagName)
	if err != nil {
		return defaultConfigPath
	}
	return value
}

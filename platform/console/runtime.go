package console

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/newbie007fx/gosca/platform/config"
	"github.com/newbie007fx/gosca/platform/infrastructure"
	"github.com/newbie007fx/gosca/platform/validation"
)

func executeCommand(cmd *cobra.Command, runner func(context.Context, config.Config, infrastructure.Services) error) error {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	cfgPath := ConfigPathFromCommand(cmd)

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}

	if err := validation.ValidateConfig(cfg); err != nil {
		return err
	}

	services, err := infrastructure.NewServices(cfg)
	if err != nil {
		return err
	}

	return runner(ctx, cfg, services)
}

func commandRunE(runner func(context.Context, config.Config, infrastructure.Services) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		return executeCommand(cmd, runner)
	}
}

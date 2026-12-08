package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ticketOrderer/config"
)

func RunCommand(defaultConfig string, run func(context.Context, *config.Config) error) error {
	path := os.Getenv("configPath")
	if path == "" {
		path = defaultConfig
	}
	cfg, err := config.LoadConfig(path)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		return fmt.Errorf("run service: %w", err)
	}
	return nil
}

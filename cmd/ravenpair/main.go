package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/ravenpair/ravenpair/internal/app"
	"github.com/ravenpair/ravenpair/internal/config"
)

var cfgFile string

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	root := &cobra.Command{
		Use:   "ravenpair",
		Short: "RavenPair — AI agent orchestration server",
	}

	root.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default: ./config/config.yaml)")

	root.AddCommand(serveCmd(), configInitCmd())

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func serveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the RavenPair API server and orchestrator",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cfgFile)
			if err != nil {
				return err
			}

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			application, err := app.Build(ctx, cfg)
			if err != nil {
				return err
			}

			// Graceful shutdown
			quit := make(chan os.Signal, 1)
			signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
			go func() {
				<-quit
				log.Info().Msg("shutting down...")
				cancel()
				application.Shutdown(ctx)
			}()

			return application.Start()
		},
	}
}

func configInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "config init",
		Short: "Write a default config.yaml to ./config/config.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "config/config.yaml"
			if cfgFile != "" {
				path = cfgFile
			}
			if err := os.MkdirAll("config", 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = f.WriteString(config.DefaultYAML())
			if err == nil {
				log.Info().Str("path", path).Msg("config written")
			}
			return err
		},
	}
}

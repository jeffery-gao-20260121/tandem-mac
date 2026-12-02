package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/mspbots/tandem/apps/api/internal/app"
)

var version = "dev"

func main() {
	root := &cobra.Command{Use: "api", Short: "Tandem gateway and services", SilenceUsage: true}
	root.AddCommand(serve(), check(), contract())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	return &cobra.Command{Use: "serve", Short: "Start the server on port 3000", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			config, err := app.Load()
			if err != nil {
				return err
			}
			service, err := app.Open(command.Context(), config, version, slog.New(slog.NewJSONHandler(os.Stdout, nil)))
			if err != nil {
				return err
			}
			defer service.Close()
			return service.Serve(command.Context())
		}}
}

func check() *cobra.Command {
	return &cobra.Command{Use: "health", Short: "Request /healthz of the local server, for the container health check", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return app.Check(command.Context())
		}}
}

func contract() *cobra.Command {
	return &cobra.Command{Use: "openapi", Short: "Print the OpenAPI contract", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			spec, err := app.Contract()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(command.OutOrStdout(), string(spec))
			return err
		}}
}

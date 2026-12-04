package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/spf13/cobra"

	"github.com/mspbots/tandem/apps/api/internal/app"
	"github.com/mspbots/tandem/apps/api/internal/domain"
	"github.com/mspbots/tandem/apps/api/internal/models"
	"github.com/mspbots/tandem/apps/api/internal/services"
	"github.com/mspbots/tandem/apps/api/internal/tasks"
)

var version = "dev"

func main() {
	root := &cobra.Command{Use: "api", Short: "Tandem gateway and services", SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(serve(), health(), openapi(), keys(), jobs())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := root.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func serve() *cobra.Command {
	return &cobra.Command{Use: "serve", Short: "Start the server on port 39300", Args: cobra.NoArgs,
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

func health() *cobra.Command {
	return &cobra.Command{Use: "health", Short: "Request /healthz of the local server, for the container health check", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return app.Check(command.Context())
		}}
}

func openapi() *cobra.Command {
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

func keys() *cobra.Command {
	var in models.SystemKeyInput
	var days int
	create := &cobra.Command{Use: "create", Short: "Create a system API key and print it once", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if command.Flags().Changed("expires-in-days") {
				in.Expires = new(time.Now().AddDate(0, 0, days))
			}
			return run(command, func(ctx context.Context, s *services.Services) error {
				key, err := s.CreateSystemKey(ctx, domain.System{}, in)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(command.OutOrStdout(), key.Key)
				return err
			})
		}}
	flags := create.Flags()
	flags.StringVar(&in.Name, "name", "", "name of the external application")
	flags.StringSliceVar(&in.Permissions, "permissions", nil, "system permissions the key carries: system.organizations.write, system.organizations.delete, system.members.write, system.members.read, system.keys.write, system.conversations.read")
	flags.IntVar(&days, "expires-in-days", 0, "days until the key expires, 1 to 365; no expiry when omitted")
	_ = create.MarkFlagRequired("name")
	_ = create.MarkFlagRequired("permissions")
	command := &cobra.Command{Use: "keys", Short: "Manage API keys"}
	command.AddCommand(create)
	return command
}

func jobs() *cobra.Command {
	once := &cobra.Command{Use: "run <task>", Short: "Run a scheduled task once: cleanup, silence, attribution or prices; skipped while another process runs it", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			return run(command, func(ctx context.Context, s *services.Services) error {
				ran, err := tasks.Run(ctx, s, args[0])
				if err != nil {
					return err
				}
				result := "skipped"
				if ran {
					result = "done"
				}
				_, err = fmt.Fprintln(command.OutOrStdout(), result)
				return err
			})
		}}
	command := &cobra.Command{Use: "tasks", Short: "Run scheduled tasks by hand"}
	command.AddCommand(once)
	return command
}

func run(command *cobra.Command, work func(context.Context, *services.Services) error) error {
	config, err := app.Load()
	if err != nil {
		return err
	}
	connected, err := app.Connect(command.Context(), config, version, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err != nil {
		return err
	}
	defer connected.Close()
	return work(command.Context(), connected.Services())
}

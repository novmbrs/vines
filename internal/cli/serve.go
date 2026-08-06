package cli

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/novmbrs/vines/internal/httpserver"
	"github.com/novmbrs/vines/internal/logging"
	"github.com/novmbrs/vines/internal/store"
	"github.com/spf13/cobra"
)

func newServeCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the redirect service",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := opts.loadConfig()
			if err != nil {
				return err
			}
			db, err := store.Open(cfg.Database.Path)
			if err != nil {
				return err
			}
			defer db.Close()

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			logger := logging.New(opts.stderr, cfg.Logging.Level)
			return httpserver.New(cfg.Server.Listen, cfg.Server.CaddyListen, db, logger).Run(ctx)
		},
	}
}

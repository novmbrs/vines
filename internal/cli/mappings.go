package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/novmbrs/vines/internal/dns"
	"github.com/novmbrs/vines/internal/domain"
	"github.com/novmbrs/vines/internal/store"
	"github.com/spf13/cobra"
)

func newAddCmd(opts *options) *cobra.Command {
	var status int
	var disabled bool
	cmd := &cobra.Command{
		Use:   "add <hostname> <destination>",
		Short: "Add a domain mapping",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			hostname, destination, err := validateMappingArgs(args[0], args[1], status)
			if err != nil {
				return err
			}
			cfg, err := opts.loadConfig()
			if err != nil {
				return err
			}
			db, err := store.Open(cfg.Database.Path)
			if err != nil {
				return err
			}
			defer db.Close()
			if err := db.Create(cmd.Context(), domain.Mapping{
				Hostname: hostname, Destination: destination, StatusCode: status, Enabled: !disabled,
			}); err != nil {
				return err
			}

			fmt.Fprintf(opts.stdout, "Added %s -> %s (%d)\n\nDNS configuration:\n", hostname, destination, status)
			instructions := dns.Instructions(hostname, cfg.DNS)
			if len(instructions) == 0 {
				fmt.Fprintln(opts.stdout, "  No public address was detected. Set dns.ipv4 or dns.ipv6 in the config.")
			}
			for _, instruction := range instructions {
				fmt.Fprintf(opts.stdout, "  %s\n", instruction)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&status, "status", 302, "redirect status code (301 or 302)")
	cmd.Flags().BoolVar(&disabled, "disabled", false, "create the mapping disabled")
	return cmd
}

func newGetCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "get <hostname>",
		Short: "Show a domain mapping",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			hostname, err := domain.NormalizeHostname(args[0])
			if err != nil {
				return err
			}
			db, err := opts.openStore()
			if err != nil {
				return err
			}
			defer db.Close()
			mapping, err := db.Get(cmd.Context(), hostname)
			if err != nil {
				return err
			}
			printMappings(opts.stdout, []domain.Mapping{mapping})
			return nil
		},
	}
}

func newListCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List domain mappings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			db, err := opts.openStore()
			if err != nil {
				return err
			}
			defer db.Close()
			mappings, err := db.List(cmd.Context())
			if err != nil {
				return err
			}
			printMappings(opts.stdout, mappings)
			return nil
		},
	}
}

func newUpdateCmd(opts *options) *cobra.Command {
	var destination string
	var status int
	var enable, disable bool
	cmd := &cobra.Command{
		Use:   "update <hostname>",
		Short: "Update a domain mapping",
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, _ []string) error {
			if enable && disable {
				return errors.New("--enable and --disable cannot be used together")
			}
			if !cmd.Flags().Changed("destination") && !cmd.Flags().Changed("status") && !enable && !disable {
				return errors.New("provide at least one change")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			hostname, err := domain.NormalizeHostname(args[0])
			if err != nil {
				return err
			}
			db, err := opts.openStore()
			if err != nil {
				return err
			}
			defer db.Close()
			mapping, err := db.Get(cmd.Context(), hostname)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("destination") {
				mapping.Destination, err = domain.ValidateDestination(destination)
				if err != nil {
					return err
				}
			}
			if cmd.Flags().Changed("status") {
				if err := domain.ValidateStatusCode(status); err != nil {
					return err
				}
				mapping.StatusCode = status
			}
			if enable || disable {
				mapping.Enabled = enable
			}
			if err := db.Update(cmd.Context(), mapping); err != nil {
				return err
			}
			fmt.Fprintf(opts.stdout, "Updated %s\n", hostname)
			return nil
		},
	}
	cmd.Flags().StringVar(&destination, "destination", "", "new exact destination URL")
	cmd.Flags().IntVar(&status, "status", 302, "new redirect status code (301 or 302)")
	cmd.Flags().BoolVar(&enable, "enable", false, "enable the mapping")
	cmd.Flags().BoolVar(&disable, "disable", false, "disable the mapping")
	return cmd
}

func newRemoveCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:     "remove <hostname>",
		Aliases: []string{"delete"},
		Short:   "Remove a domain mapping",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			hostname, err := domain.NormalizeHostname(args[0])
			if err != nil {
				return err
			}
			db, err := opts.openStore()
			if err != nil {
				return err
			}
			defer db.Close()
			if err := db.Delete(cmd.Context(), hostname); err != nil {
				return err
			}
			fmt.Fprintf(opts.stdout, "Removed %s\n", hostname)
			return nil
		},
	}
}

func (opts *options) openStore() (*store.Store, error) {
	cfg, err := opts.loadConfig()
	if err != nil {
		return nil, err
	}
	return store.Open(cfg.Database.Path)
}

func validateMappingArgs(hostnameValue, destinationValue string, status int) (string, string, error) {
	hostname, err := domain.NormalizeHostname(hostnameValue)
	if err != nil {
		return "", "", err
	}
	destination, err := domain.ValidateDestination(destinationValue)
	if err != nil {
		return "", "", err
	}
	if err := domain.ValidateStatusCode(status); err != nil {
		return "", "", err
	}
	return hostname, destination, nil
}

func printMappings(output interface{ Write([]byte) (int, error) }, mappings []domain.Mapping) {
	writer := tabwriter.NewWriter(output, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "HOSTNAME\tDESTINATION\tSTATUS\tENABLED")
	for _, mapping := range mappings {
		fmt.Fprintf(writer, "%s\t%s\t%d\t%t\n", mapping.Hostname, mapping.Destination, mapping.StatusCode, mapping.Enabled)
	}
	writer.Flush()
}

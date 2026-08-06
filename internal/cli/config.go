package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/novmbrs/vines/internal/config"
	"github.com/spf13/cobra"
)

func newConfigCmd(opts *options) *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "Manage the Vines configuration"}
	cmd.AddCommand(newConfigInitCmd(opts), newConfigPathCmd(opts), newConfigShowCmd(opts), newConfigEditCmd(opts))
	return cmd
}

func newConfigInitCmd(opts *options) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a default configuration file",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := config.Write(opts.configPath, config.Default(), force); err != nil {
				return err
			}
			fmt.Fprintf(opts.stdout, "Created %s\n", opts.configPath)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "replace an existing configuration file")
	return cmd
}

func newConfigPathCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the configuration file path",
		Args:  cobra.NoArgs,
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Fprintln(opts.stdout, opts.configPath)
		},
	}
}

func newConfigShowCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Print the configuration file",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			contents, err := os.ReadFile(opts.configPath)
			if err != nil {
				return fmt.Errorf("read config: %w", err)
			}
			_, err = opts.stdout.Write(contents)
			return err
		},
	}
}

func newConfigEditCmd(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "edit",
		Short: "Open the configuration file in your editor",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if _, err := os.Stat(opts.configPath); os.IsNotExist(err) {
				if err := config.Write(opts.configPath, config.Default(), false); err != nil {
					return err
				}
			} else if err != nil {
				return fmt.Errorf("check config: %w", err)
			}

			editor := os.Getenv("VISUAL")
			if editor == "" {
				editor = os.Getenv("EDITOR")
			}
			parts := strings.Fields(editor)
			if len(parts) == 0 {
				return fmt.Errorf("set VISUAL or EDITOR to use `vines config edit`")
			}
			process := exec.CommandContext(cmd.Context(), parts[0], append(parts[1:], opts.configPath)...)
			process.Stdin = opts.stdin
			process.Stdout = opts.stdout
			process.Stderr = opts.stderr
			if err := process.Run(); err != nil {
				return fmt.Errorf("run editor: %w", err)
			}
			_, err := config.Load(opts.configPath)
			return err
		},
	}
}

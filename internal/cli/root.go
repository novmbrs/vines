package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/novmbrs/vines/internal/config"
	"github.com/spf13/cobra"
)

type options struct {
	configPath string
	stdin      io.Reader
	stdout     io.Writer
	stderr     io.Writer
}

// Execute runs the Vines command using the process streams and default config path.
func Execute() error {
	path, err := config.DefaultPath()
	if err != nil {
		return err
	}
	return newRootCmd(os.Stdin, os.Stdout, os.Stderr, path).Execute()
}

func newRootCmd(stdin io.Reader, stdout, stderr io.Writer, defaultConfigPath string) *cobra.Command {
	opts := &options{configPath: defaultConfigPath, stdin: stdin, stdout: stdout, stderr: stderr}
	cmd := &cobra.Command{
		Use:           "vines",
		Short:         "Redirect domains to exact destination URLs",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.PersistentFlags().StringVar(&opts.configPath, "config", defaultConfigPath, "path to the configuration file")

	cmd.AddCommand(
		newAddCmd(opts),
		newGetCmd(opts),
		newListCmd(opts),
		newUpdateCmd(opts),
		newRemoveCmd(opts),
		newConfigCmd(opts),
		newServeCmd(opts),
	)
	return cmd
}

func (opts *options) loadConfig() (config.Config, error) {
	cfg, err := config.Load(opts.configPath)
	if err != nil {
		return config.Config{}, fmt.Errorf("%w (run `vines config init` to create one)", err)
	}
	return cfg, nil
}

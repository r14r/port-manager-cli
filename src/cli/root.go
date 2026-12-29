package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/port-manager/port-manager-cli/src/config"
	"github.com/port-manager/port-manager-cli/src/store"
)

type rootOptions struct {
	configPath string
	version    string
}

// NewRootCmd constructs the root cobra command for port-manager.
func NewRootCmd(version string) *cobra.Command {
	opts := &rootOptions{
		version: version,
	}

	rootCmd := &cobra.Command{
		Use:   "port-manager",
		Short: "Manage local ports and multi-port applications in a global YAML registry",
		Long: `port-manager tracks local port allocations across single-port services
and multi-port applications (with optional reserved port ranges and named ports).

By default, ports.yaml is resolved relative to the installation prefix:
  Install: /usr/local/bin/port-manager
  Ports:   /usr/local/etc/port-manager/ports.yaml

Override the registry path with --config / -c or the PORT_MANAGER_CONFIG env var.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
	}

	rootCmd.PersistentFlags().StringVarP(&opts.configPath, "config", "c", "", "Path to ports.yaml (defaults to <install-prefix>/etc/port-manager/ports.yaml)")

	rootCmd.AddCommand(
		newListCmd(opts),
		newAddCmd(opts),
		newUpdateCmd(opts),
		newDeleteCmd(opts),
		newGetCmd(opts),
		newCheckCmd(opts),
		newScanCmd(opts),
		newInfoCmd(opts),
	)

	return rootCmd
}

func (o *rootOptions) openStore() (*store.Store, error) {
	path, err := config.ResolvePortsFile(o.configPath)
	if err != nil {
		return nil, err
	}
	return store.New(path), nil
}

func printWarnings(cmd *cobra.Command, warnings []string) {
	for _, w := range warnings {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: %s\n", w)
	}
}

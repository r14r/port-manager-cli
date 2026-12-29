package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/port-manager/port-manager-cli/src/store"
)

func newDeleteCmd(root *rootOptions) *cobra.Command {
	var (
		group    string
		name     string
		port     int
		portName string
	)

	cmd := &cobra.Command{
		Use:     "delete [group/name]",
		Aliases: []string{"rm", "remove"},
		Short:   "Delete a port definition, multi-port application, or named port",
		Example: `  # Delete an entry by group/name
  port-manager delete infra/postgres

  # Delete an entry by flags
  port-manager delete --group infra --name postgres

  # Delete an entry by its port number
  port-manager delete --port 5432

  # Delete only a single named port from a multi-port application
  port-manager delete Linedance/20_APPS_Web --port-name Ollama`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				if name != "" {
					return errors.New("specify target either as positional argument or via --name, not both")
				}
				name = args[0]
			}
			if name == "" && port == 0 {
				return errors.New("specify target entry via [group/name], --name, or --port")
			}

			s, err := root.openStore()
			if err != nil {
				return err
			}
			result, err := s.Delete(store.Target{
				Group: group,
				Name:  name,
				Port:  port,
			}, portName)
			if err != nil {
				return err
			}

			if portName != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Removed named port %q from %s (%s)\n", portName, result.ID(), s.Path())
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted %s (%s)\n", result.ID(), s.Path())
			return nil
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "", "Entry group")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Entry name (or group/name)")
	cmd.Flags().IntVarP(&port, "port", "p", 0, "Locate entry by port number")
	cmd.Flags().StringVar(&portName, "port-name", "", "Delete only this named port from a multi-port application")

	return cmd
}

package cli

import (
	"github.com/spf13/cobra"

	"github.com/port-manager/port-manager-cli/src/store"
)

func newListCmd(root *rootOptions) *cobra.Command {
	var (
		group  string
		name   string
		port   int
		path   string
		search string
		flat   bool
		sortBy string
		output string
	)

	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List registered ports and multi-port applications",
		Example: `  # List all registered ports
  port-manager list

  # Filter by group
  port-manager list --group Linedance

  # Expand multi-port apps into one row per port, sorted by port number
  port-manager list --flat --sort port

  # Output as YAML or JSON
  port-manager list -o yaml
  port-manager list -o json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := root.openStore()
			if err != nil {
				return err
			}
			entries, err := s.List(store.ListFilter{
				Group:  group,
				Name:   name,
				Port:   port,
				Path:   path,
				Search: search,
				SortBy: sortBy,
			})
			if err != nil {
				return err
			}
			return writeEntries(cmd.OutOrStdout(), entries, output, flat, sortBy)
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "", "Filter by group")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Filter by name (substring or group/name)")
	cmd.Flags().IntVarP(&port, "port", "p", 0, "Filter to entries owning this port")
	cmd.Flags().StringVarP(&path, "path", "a", "", "Filter by application path substring")
	cmd.Flags().StringVarP(&search, "search", "s", "", "Search across group, name, purpose, path, and named ports")
	cmd.Flags().BoolVar(&flat, "flat", false, "Expand multi-port applications into one row per named port")
	cmd.Flags().StringVar(&sortBy, "sort", "group", "Sort order: group, name, or port")
	cmd.Flags().StringVarP(&output, "output", "o", "table", "Output format: table, yaml, or json")

	return cmd
}

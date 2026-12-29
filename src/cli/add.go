package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/port-manager/port-manager-cli/src/model"
)

func newAddCmd(root *rootOptions) *cobra.Command {
	var (
		group      string
		name       string
		purpose    string
		port       int
		appPath    string
		rangeStr   string
		namedPorts []string
		output     string
	)

	cmd := &cobra.Command{
		Use:   "add [group/name]",
		Short: "Add a new port definition or multi-port application",
		Long: `Add a single-port definition or a multi-port application to ports.yaml.

The application identifier can be supplied via --group and --name, or using
the shorthand positional argument "group/name" (e.g. Linedance/20_APPS_Web).`,
		Example: `  # Add a single-port service
  port-manager add -g infra -n postgres -p 5432 -P "Local PostgreSQL DB" -a /usr/local/var/postgres

  # Add a multi-port application with a port range and named ports
  port-manager add Linedance/20_APPS_Web \
    --range 68000-68999 \
    --ports "Backend=68100,Frontend=68000,Ollama=68434" \
    --purpose "Linedance Web App" \
    --path /Projects/Linedance/20_APPS_Web

  # Repeatable --ports with optional per-port purpose
  port-manager add -g Linedance -n 20_APPS_Web -r 68000-68999 \
    -m Backend=68100:API -m Frontend=68000:UI -m Ollama=68434:LLM`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				if name != "" {
					return errors.New("specify name either as positional argument or via --name, not both")
				}
				name = args[0]
			}
			if name == "" {
				return errors.New("name is required (use --name or positional [group/name])")
			}

			resolvedGroup, resolvedName := model.SplitGroupName(group, name)
			entry := model.Entry{
				Group:   resolvedGroup,
				Name:    resolvedName,
				Purpose: purpose,
				Port:    port,
				AppPath: appPath,
			}

			if rangeStr != "" {
				pr, err := model.ParsePortRange(rangeStr)
				if err != nil {
					return err
				}
				entry.PortRange = pr
			}

			if len(namedPorts) > 0 {
				parsed, err := model.ParseNamedPorts(namedPorts)
				if err != nil {
					return err
				}
				entry.Ports = parsed
			}

			s, err := root.openStore()
			if err != nil {
				return err
			}
			added, err := s.Add(entry)
			if err != nil {
				return err
			}

			printWarnings(cmd, added.NonStandardPortWarnings())

			if output != "" && output != "text" {
				return writeSingleEntry(cmd.OutOrStdout(), added, output)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added %s (%s)\n", added.ID(), s.Path())
			return writeSingleEntry(cmd.OutOrStdout(), added, "table")
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "", "Group name (defaults to \"default\" unless group/name shorthand is used)")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Port or application name (supports group/name shorthand)")
	cmd.Flags().StringVarP(&purpose, "purpose", "P", "", "Purpose or description")
	cmd.Flags().IntVarP(&port, "port", "p", 0, "Single port number")
	cmd.Flags().StringVarP(&appPath, "path", "a", "", "Application path")
	cmd.Flags().StringVar(&appPath, "app-path", "", "Application path (alias for --path)")
	_ = cmd.Flags().MarkHidden("app-path")
	cmd.Flags().StringVarP(&rangeStr, "range", "r", "", "Port range for multi-port app (e.g. 68000-68999)")
	cmd.Flags().StringArrayVarP(&namedPorts, "ports", "m", nil, "Named ports (Name=Port or Name=Port:Purpose, comma-separated or repeatable)")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output format: table, yaml, or json")

	return cmd
}

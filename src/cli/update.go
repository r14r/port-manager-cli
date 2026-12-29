package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/port-manager/port-manager-cli/src/model"
	"github.com/port-manager/port-manager-cli/src/store"
)

func newUpdateCmd(root *rootOptions) *cobra.Command {
	var (
		group        string
		name         string
		byPort       int
		newGroup     string
		newName      string
		purpose      string
		appPath      string
		port         int
		rangeStr     string
		clearRange   bool
		namedPorts   []string
		removePorts  []string
		replacePorts bool
		output       string
	)

	cmd := &cobra.Command{
		Use:     "update [group/name]",
		Aliases: []string{"edit", "set"},
		Short:   "Update an existing port definition or multi-port application",
		Long: `Update metadata, port assignment, port range, or named ports on an existing entry.

Locate the entry via positional [group/name], --group/--name, or --by-port.`,
		Example: `  # Update a single-port service
  port-manager update infra/postgres --port 5433 --purpose "Postgres 17"

  # Add or update named ports on a multi-port application
  port-manager update Linedance/20_APPS_Web --ports "Redis=68200:Cache,Backend=68101"

  # Remove a named port from a multi-port application
  port-manager update Linedance/20_APPS_Web --remove-port Ollama

  # Update the reserved port range
  port-manager update Linedance/20_APPS_Web --range 68000-69999

  # Update an entry looked up by its current port
  port-manager update --by-port 5432 --path /opt/homebrew/var/postgresql`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				if name != "" {
					return errors.New("specify target either as positional argument or via --name, not both")
				}
				name = args[0]
			}
			if name == "" && byPort == 0 {
				return errors.New("specify target entry via [group/name], --name, or --by-port")
			}

			var patch store.UpdatePatch
			changed := false

			if cmd.Flags().Changed("new-group") {
				patch.NewGroup = &newGroup
				changed = true
			}
			if cmd.Flags().Changed("new-name") {
				patch.NewName = &newName
				changed = true
			}
			if cmd.Flags().Changed("purpose") {
				patch.Purpose = &purpose
				changed = true
			}
			if cmd.Flags().Changed("path") || cmd.Flags().Changed("app-path") {
				patch.AppPath = &appPath
				changed = true
			}
			if cmd.Flags().Changed("port") {
				patch.Port = &port
				changed = true
			}
			if clearRange {
				patch.ClearRange = true
				changed = true
			}
			if cmd.Flags().Changed("range") {
				pr, err := model.ParsePortRange(rangeStr)
				if err != nil {
					return err
				}
				patch.PortRange = pr
				changed = true
			}
			if len(namedPorts) > 0 {
				parsed, err := model.ParseNamedPorts(namedPorts)
				if err != nil {
					return err
				}
				patch.UpsertPorts = parsed
				changed = true
			}
			if len(removePorts) > 0 {
				patch.RemovePorts = removePorts
				changed = true
			}
			if replacePorts {
				patch.ReplacePorts = true
				changed = true
			}

			if !changed {
				return errors.New("no update flags provided; specify at least one field to update")
			}

			s, err := root.openStore()
			if err != nil {
				return err
			}
			updated, err := s.Update(store.Target{
				Group: group,
				Name:  name,
				Port:  byPort,
			}, patch)
			if err != nil {
				return err
			}

			printWarnings(cmd, updated.NonStandardPortWarnings())

			if output != "" && output != "text" {
				return writeSingleEntry(cmd.OutOrStdout(), updated, output)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated %s (%s)\n", updated.ID(), s.Path())
			return writeSingleEntry(cmd.OutOrStdout(), updated, "table")
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "", "Target entry group")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Target entry name (or group/name)")
	cmd.Flags().IntVar(&byPort, "by-port", 0, "Locate target entry by an existing port number")
	cmd.Flags().StringVar(&newGroup, "new-group", "", "Move entry to a new group")
	cmd.Flags().StringVar(&newName, "new-name", "", "Rename the entry")
	cmd.Flags().StringVarP(&purpose, "purpose", "P", "", "New purpose or description")
	cmd.Flags().StringVarP(&appPath, "path", "a", "", "New application path")
	cmd.Flags().StringVar(&appPath, "app-path", "", "New application path (alias for --path)")
	_ = cmd.Flags().MarkHidden("app-path")
	cmd.Flags().IntVarP(&port, "port", "p", 0, "Set single port number (converts entry to single-port)")
	cmd.Flags().StringVarP(&rangeStr, "range", "r", "", "Set or update port range (e.g. 68000-68999)")
	cmd.Flags().BoolVar(&clearRange, "clear-range", false, "Remove the reserved port range")
	cmd.Flags().StringArrayVarP(&namedPorts, "ports", "m", nil, "Add or update named ports (Name=Port or Name=Port:Purpose, comma-separated or repeatable)")
	cmd.Flags().StringArrayVar(&removePorts, "remove-port", nil, "Remove named port(s) by name (comma-separated or repeatable)")
	cmd.Flags().BoolVar(&replacePorts, "replace-ports", false, "Replace all existing named ports with those specified in --ports")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output format: table, yaml, or json")

	return cmd
}

package cli

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/port-manager/port-manager-cli/src/model"
	"github.com/port-manager/port-manager-cli/src/store"
)

func newGetCmd(root *rootOptions) *cobra.Command {
	var (
		group  string
		name   string
		port   int
		output string
	)

	cmd := &cobra.Command{
		Use:     "get [group/name]",
		Aliases: []string{"show"},
		Short:   "Show detailed information for a single port entry or application",
		Example: `  port-manager get Linedance/20_APPS_Web
  port-manager get --port 68100
  port-manager get Linedance/20_APPS_Web -o yaml`,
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
			entry, err := s.Get(store.Target{
				Group: group,
				Name:  name,
				Port:  port,
			})
			if err != nil {
				return err
			}
			return writeSingleEntry(cmd.OutOrStdout(), entry, output)
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "", "Entry group")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Entry name (or group/name)")
	cmd.Flags().IntVarP(&port, "port", "p", 0, "Locate entry by port number")
	cmd.Flags().StringVarP(&output, "output", "o", "table", "Output format: table, yaml, or json")

	return cmd
}

func newCheckCmd(root *rootOptions) *cobra.Command {
	var probeLive bool

	cmd := &cobra.Command{
		Use:   "check <port|start-end>",
		Short: "Check whether a port or port range is available in the registry",
		Example: `  port-manager check 68100
  port-manager check 68000-68999
  port-manager check 5432 --live`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw := strings.TrimSpace(args[0])
			s, err := root.openStore()
			if err != nil {
				return err
			}

			if strings.Contains(raw, "-") {
				pr, err := model.ParsePortRange(raw)
				if err != nil {
					return err
				}
				conflicts, err := s.FindRangeConflicts(*pr)
				if err != nil {
					return err
				}
				if len(conflicts) == 0 {
					fmt.Fprintf(cmd.OutOrStdout(), "Port range %s is available in registry.\n", pr.String())
					return nil
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Port range %s conflicts with %d entry(s):\n", pr.String(), len(conflicts))
				for _, c := range conflicts {
					if c.PortRange != nil {
						fmt.Fprintf(cmd.OutOrStdout(), "  - %s (range %s)\n", c.ID(), c.PortRange.String())
					} else {
						fmt.Fprintf(cmd.OutOrStdout(), "  - %s (ports %v)\n", c.ID(), c.AllPorts())
					}
				}
				return fmt.Errorf("port range %s is not available", pr.String())
			}

			portNum, err := strconv.Atoi(raw)
			if err != nil || portNum <= 0 {
				return fmt.Errorf("invalid port or range %q", raw)
			}

			matches, err := s.FindByPort(portNum)
			if err != nil {
				return err
			}

			inUseRegistry := len(matches) > 0
			if !inUseRegistry {
				fmt.Fprintf(cmd.OutOrStdout(), "Port %d is available in registry.\n", portNum)
			} else {
				for _, m := range matches {
					switch m.MatchType {
					case "port":
						fmt.Fprintf(cmd.OutOrStdout(), "Port %d is registered to %s (%s)\n", portNum, m.Entry.ID(), emptyDash(m.Entry.Purpose))
					case "named_port":
						fmt.Fprintf(cmd.OutOrStdout(), "Port %d is registered to %s as %q\n", portNum, m.Entry.ID(), m.PortName)
					case "range":
						fmt.Fprintf(cmd.OutOrStdout(), "Port %d is inside reserved range %s of %s (not explicitly named)\n", portNum, m.Entry.PortRange.String(), m.Entry.ID())
					}
				}
			}

			if probeLive {
				if portNum > model.MaxStandardPort {
					fmt.Fprintf(cmd.OutOrStdout(), "Live probe skipped: port %d exceeds standard TCP range (1-%d).\n", portNum, model.MaxStandardPort)
				} else {
					conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", portNum), 300*time.Millisecond)
					if dialErr == nil {
						_ = conn.Close()
						fmt.Fprintf(cmd.OutOrStdout(), "Live check: 127.0.0.1:%d is LISTENING.\n", portNum)
					} else {
						fmt.Fprintf(cmd.OutOrStdout(), "Live check: 127.0.0.1:%d is not listening.\n", portNum)
					}
				}
			}

			if inUseRegistry {
				return fmt.Errorf("port %d is already allocated", portNum)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&probeLive, "live", false, "Also probe 127.0.0.1:<port> via TCP to check if a local process is listening")

	return cmd
}

func newInfoCmd(root *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "info",
		Aliases: []string{"config"},
		Short:   "Show port-manager installation, resolved ports.yaml path, and summary",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := root.openStore()
			if err != nil {
				return err
			}
			exePath, _ := os.Executable()
			reg, err := s.Load()
			if err != nil {
				return err
			}

			totalPorts := 0
			multiApps := 0
			for _, e := range reg.Entries {
				totalPorts += len(e.AllPorts())
				if e.IsMultiPort() {
					multiApps++
				}
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Version:          %s\n", root.version)
			fmt.Fprintf(cmd.OutOrStdout(), "Executable:       %s\n", exePath)
			fmt.Fprintf(cmd.OutOrStdout(), "Ports File:       %s\n", s.Path())
			fmt.Fprintf(cmd.OutOrStdout(), "File Exists:      %t\n", s.Exists())
			fmt.Fprintf(cmd.OutOrStdout(), "Entries:          %d (%d multi-port apps)\n", len(reg.Entries), multiApps)
			fmt.Fprintf(cmd.OutOrStdout(), "Assigned Ports:   %d\n", totalPorts)
			return nil
		},
	}
	return cmd
}

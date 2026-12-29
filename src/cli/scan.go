package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/port-manager/port-manager-cli/src/model"
	"github.com/port-manager/port-manager-cli/src/scanner"
	"github.com/port-manager/port-manager-cli/src/store"
)

func newScanCmd(root *rootOptions) *cobra.Command {
	var (
		maxDepth     int
		unregistered bool
		register     bool
		group        string
		name         string
		purpose      string
		rangeStr     string
		output       string
	)

	cmd := &cobra.Command{
		Use:   "scan [dir]",
		Short: "Scan a folder for apps and files containing possible ports",
		Long: `Scan the current directory (or [dir]) for applications and configuration/source
files containing port definitions, including:
  - .env and .env.* files
  - Dockerfile, docker-compose.yml/yaml, compose.yml/yaml
  - Vue, Vite, Nuxt, React, Next.js, Angular, Node.js (package.json, vite/vue/nuxt/next configs)
  - Laravel / PHP (composer.json, artisan, config/*.php, .env)
  - FastAPI / Python (uvicorn, Flask, Django, Streamlit, *.py)
  - Go, Spring Boot, Nginx, Caddy, Makefiles, justfiles, Procfiles, and config files

Discovered ports are cross-referenced against ports.yaml to show whether each port
is free or already registered. Pass --register to add discovered ports directly.`,
		Example: `  # Scan current folder
  port-manager scan

  # Scan a specific project folder
  port-manager scan /Projects/Linedance/20_APPS_Web

  # Show only unregistered ports as JSON
  port-manager scan --unregistered -o json

  # Scan and register discovered ports as a multi-port application
  port-manager scan /Projects/Linedance/20_APPS_Web --register --group Linedance --name 20_APPS_Web --range 68000-68999`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetDir := "."
			if len(args) == 1 {
				targetDir = args[0]
			}

			res, err := scanner.Scan(targetDir, scanner.Options{MaxDepth: maxDepth})
			if err != nil {
				return err
			}

			s, err := root.openStore()
			if err != nil {
				return err
			}

			annotateFindingsWithStore(res, s)

			if unregistered {
				var filtered []scanner.Finding
				for _, f := range res.Findings {
					if f.Status == "free" {
						filtered = append(filtered, f)
					}
				}
				res.Findings = filtered
			}

			if register {
				entry, err := registerScanResult(s, res, group, name, purpose, rangeStr)
				if err != nil {
					return err
				}
				printWarnings(cmd, entry.NonStandardPortWarnings())
				fmt.Fprintf(cmd.OutOrStdout(), "Registered %s from scan (%s)\n", entry.ID(), s.Path())
				return writeSingleEntry(cmd.OutOrStdout(), entry, "table")
			}

			return writeScanResult(cmd.OutOrStdout(), res, output)
		},
	}

	cmd.Flags().IntVarP(&maxDepth, "depth", "d", 5, "Maximum directory recursion depth (0 for unlimited)")
	cmd.Flags().BoolVar(&unregistered, "unregistered", false, "Only show discovered ports not yet registered in ports.yaml")
	cmd.Flags().BoolVar(&register, "register", false, "Register discovered ports into ports.yaml")
	cmd.Flags().StringVarP(&group, "group", "g", "", "Group name when using --register")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Application name when using --register (defaults to folder name)")
	cmd.Flags().StringVarP(&purpose, "purpose", "P", "", "Purpose description when using --register")
	cmd.Flags().StringVarP(&rangeStr, "range", "r", "", "Optional port range when using --register (e.g. 68000-68999)")
	cmd.Flags().StringVarP(&output, "output", "o", "table", "Output format: table, yaml, or json")

	return cmd
}

func annotateFindingsWithStore(res *scanner.Result, s *store.Store) {
	for i := range res.Findings {
		matches, err := s.FindByPort(res.Findings[i].Port)
		if err != nil || len(matches) == 0 {
			res.Findings[i].Status = "free"
			continue
		}
		m := matches[0]
		switch m.MatchType {
		case "port":
			res.Findings[i].Status = "registered"
			res.Findings[i].Registered = m.Entry.ID()
		case "named_port":
			res.Findings[i].Status = "registered"
			res.Findings[i].Registered = fmt.Sprintf("%s (%s)", m.Entry.ID(), m.PortName)
		case "range":
			res.Findings[i].Status = "range"
			res.Findings[i].Registered = fmt.Sprintf("%s (%s)", m.Entry.ID(), m.Entry.PortRange.String())
		}
	}
}

func registerScanResult(s *store.Store, res *scanner.Result, group, name, purpose, rangeStr string) (model.Entry, error) {
	if len(res.Findings) == 0 {
		return model.Entry{}, errors.New("no ports discovered to register")
	}

	if strings.TrimSpace(name) == "" {
		name = filepath.Base(res.RootDir)
	}
	resolvedGroup, resolvedName := model.SplitGroupName(group, name)

	if strings.TrimSpace(purpose) == "" && len(res.Apps) > 0 {
		fwSet := make(map[string]bool)
		var fws []string
		for _, a := range res.Apps {
			for _, fw := range a.Frameworks {
				if !fwSet[fw] {
					fwSet[fw] = true
					fws = append(fws, fw)
				}
			}
		}
		sort.Strings(fws)
		if len(fws) > 0 {
			purpose = "Detected: " + strings.Join(fws, ", ")
		}
	}

	// Collect unique ports with deterministic unique names
	portToName := make(map[int]string)
	var uniquePorts []int
	for _, f := range res.Findings {
		if _, exists := portToName[f.Port]; exists {
			continue
		}
		portToName[f.Port] = f.Name
		uniquePorts = append(uniquePorts, f.Port)
	}
	sort.Ints(uniquePorts)

	entry := model.Entry{
		Group:   resolvedGroup,
		Name:    resolvedName,
		Purpose: purpose,
		AppPath: res.RootDir,
	}

	var pr *model.PortRange
	if strings.TrimSpace(rangeStr) != "" {
		var err error
		pr, err = model.ParsePortRange(rangeStr)
		if err != nil {
			return model.Entry{}, err
		}
	}

	if len(uniquePorts) == 1 && pr == nil {
		entry.Port = uniquePorts[0]
	} else {
		entry.PortRange = pr
		usedNames := make(map[string]int)
		for _, p := range uniquePorts {
			baseName := strings.TrimSpace(portToName[p])
			if baseName == "" {
				baseName = fmt.Sprintf("port-%d", p)
			}
			key := strings.ToLower(baseName)
			usedNames[key]++
			finalName := baseName
			if usedNames[key] > 1 {
				finalName = fmt.Sprintf("%s-%d", baseName, p)
			}
			entry.Ports = append(entry.Ports, model.NamedPort{
				Name: finalName,
				Port: p,
			})
		}
	}

	return s.Add(entry)
}

func writeScanResult(w io.Writer, res *scanner.Result, format string) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "table":
		fmt.Fprintf(w, "Scanned: %s\n", res.RootDir)
		if len(res.Apps) > 0 {
			fmt.Fprintln(w, "\nDetected Apps:")
			tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "PATH\tFRAMEWORKS")
			for _, a := range res.Apps {
				fmt.Fprintf(tw, "%s\t%s\n", a.Path, strings.Join(a.Frameworks, ", "))
			}
			_ = tw.Flush()
		}
		if len(res.Findings) == 0 {
			fmt.Fprintln(w, "\nNo port definitions found.")
			return nil
		}
		fmt.Fprintln(w, "\nDiscovered Ports:")
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "PORT\tNAME\tSOURCE\tFILE\tSTATUS\tDETAIL")
		for _, f := range res.Findings {
			loc := f.File
			if f.Line > 0 {
				loc = fmt.Sprintf("%s:%d", f.File, f.Line)
			}
			status := f.Status
			if f.Registered != "" {
				status = fmt.Sprintf("%s: %s", f.Status, f.Registered)
			}
			detail := f.Detail
			if len(detail) > 60 {
				detail = detail[:57] + "..."
			}
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n",
				f.Port,
				emptyDash(f.Name),
				f.Source,
				loc,
				emptyDash(status),
				emptyDash(detail),
			)
		}
		return tw.Flush()
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(res)
	case "yaml", "yml":
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		defer enc.Close()
		return enc.Encode(res)
	default:
		return fmt.Errorf("unsupported output format %q (expected table, yaml, or json)", format)
	}
}

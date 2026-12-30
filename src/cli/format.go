package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"gopkg.in/yaml.v3"

	"github.com/port-manager/port-manager-cli/src/model"
)

type flatPortRow struct {
	Group    string `json:"group" yaml:"group"`
	Name     string `json:"name" yaml:"name"`
	PortName string `json:"port_name,omitempty" yaml:"port_name,omitempty"`
	Port     int    `json:"port,omitempty" yaml:"port,omitempty"`
	Range    string `json:"port_range,omitempty" yaml:"port_range,omitempty"`
	Purpose  string `json:"purpose,omitempty" yaml:"purpose,omitempty"`
	AppPath  string `json:"app_path,omitempty" yaml:"app_path,omitempty"`
}

func flattenEntries(entries []model.Entry, sortBy string) []flatPortRow {
	var rows []flatPortRow
	for _, e := range entries {
		rangeStr := ""
		if e.PortRange != nil {
			rangeStr = e.PortRange.String()
		}
		if !e.IsMultiPort() {
			rows = append(rows, flatPortRow{
				Group:   e.Group,
				Name:    e.Name,
				Port:    e.Port,
				Purpose: e.Purpose,
				AppPath: e.AppPath,
			})
			continue
		}
		if len(e.Ports) == 0 {
			rows = append(rows, flatPortRow{
				Group:   e.Group,
				Name:    e.Name,
				Range:   rangeStr,
				Purpose: e.Purpose,
				AppPath: e.AppPath,
			})
			continue
		}
		for _, np := range e.Ports {
			purpose := np.Purpose
			if purpose == "" {
				purpose = e.Purpose
			}
			rows = append(rows, flatPortRow{
				Group:    e.Group,
				Name:     e.Name,
				PortName: np.Name,
				Port:     np.Port,
				Range:    rangeStr,
				Purpose:  purpose,
				AppPath:  e.AppPath,
			})
		}
	}

	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "port":
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].Port != rows[j].Port {
				return rows[i].Port < rows[j].Port
			}
			return strings.ToLower(rows[i].Group+"/"+rows[i].Name) < strings.ToLower(rows[j].Group+"/"+rows[j].Name)
		})
	case "name":
		sort.Slice(rows, func(i, j int) bool {
			ni, nj := strings.ToLower(rows[i].Name), strings.ToLower(rows[j].Name)
			if ni != nj {
				return ni < nj
			}
			return rows[i].Port < rows[j].Port
		})
	}
	return rows
}

func writeEntries(w io.Writer, entries []model.Entry, format string, flat bool, sortBy string) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "table":
		if flat {
			return writeFlatTable(w, flattenEntries(entries, sortBy))
		}
		return writeEntryTable(w, entries)
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if flat {
			rows := flattenEntries(entries, sortBy)
			if rows == nil {
				rows = []flatPortRow{}
			}
			return enc.Encode(rows)
		}
		if entries == nil {
			entries = []model.Entry{}
		}
		return enc.Encode(entries)
	case "yaml", "yml":
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		defer enc.Close()
		if flat {
			rows := flattenEntries(entries, sortBy)
			if rows == nil {
				rows = []flatPortRow{}
			}
			return enc.Encode(rows)
		}
		if entries == nil {
			entries = []model.Entry{}
		}
		return enc.Encode(entries)
	default:
		return fmt.Errorf("unsupported output format %q (expected table, yaml, or json)", format)
	}
}

func writeEntryTable(w io.Writer, entries []model.Entry) error {
	if len(entries) == 0 {
		fmt.Fprintln(w, "No ports registered.")
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "GROUP\tNAME\tPORT / RANGE\tNAMED PORTS\tPURPOSE\tAPP PATH")
	for _, e := range entries {
		portCol := "-"
		namedCol := "-"
		if !e.IsMultiPort() {
			portCol = fmt.Sprintf("%d", e.Port)
		} else {
			if e.PortRange != nil {
				portCol = e.PortRange.String()
			}
			if len(e.Ports) > 0 {
				parts := make([]string, 0, len(e.Ports))
				for _, np := range e.Ports {
					parts = append(parts, fmt.Sprintf("%s=%d", np.Name, np.Port))
				}
				namedCol = strings.Join(parts, ", ")
			}
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			e.Group,
			e.Name,
			portCol,
			namedCol,
			emptyDash(e.Purpose),
			emptyDash(e.AppPath),
		)
	}
	return tw.Flush()
}

func writeFlatTable(w io.Writer, rows []flatPortRow) error {
	if len(rows) == 0 {
		fmt.Fprintln(w, "No ports registered.")
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "GROUP\tNAME\tPORT NAME\tPORT\tRANGE\tPURPOSE\tAPP PATH")
	for _, r := range rows {
		portStr := "-"
		if r.Port > 0 {
			portStr = fmt.Sprintf("%d", r.Port)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			r.Group,
			r.Name,
			emptyDash(r.PortName),
			portStr,
			emptyDash(r.Range),
			emptyDash(r.Purpose),
			emptyDash(r.AppPath),
		)
	}
	return tw.Flush()
}

func writeSingleEntry(w io.Writer, e model.Entry, format string) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "table":
		fmt.Fprintf(w, "App:         %s\n", e.ID())
		fmt.Fprintf(w, "Group:       %s\n", e.Group)
		fmt.Fprintf(w, "Name:        %s\n", e.Name)
		fmt.Fprintf(w, "Purpose:     %s\n", emptyDash(e.Purpose))
		fmt.Fprintf(w, "App Path:    %s\n", emptyDash(e.AppPath))
		if !e.IsMultiPort() {
			fmt.Fprintf(w, "Port:        %d\n", e.Port)
			return nil
		}
		if e.PortRange != nil {
			fmt.Fprintf(w, "Port Range:  %s\n", e.PortRange.String())
		}
		if len(e.Ports) > 0 {
			fmt.Fprintln(w, "Named Ports:")
			tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
			for _, np := range e.Ports {
				if np.Purpose != "" {
					fmt.Fprintf(tw, "  %s\t= %d\t(%s)\n", np.Name, np.Port, np.Purpose)
				} else {
					fmt.Fprintf(tw, "  %s\t= %d\n", np.Name, np.Port)
				}
			}
			return tw.Flush()
		}
		return nil
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(e)
	case "yaml", "yml":
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		defer enc.Close()
		return enc.Encode(e)
	case "env", "dotenv":
		if !e.IsMultiPort() {
			fmt.Fprintf(w, "PORT=%d\n", e.Port)
			return nil
		}
		for _, np := range e.Ports {
			fmt.Fprintf(w, "%s=%d\n", toEnvPortKey(np.Name), np.Port)
		}
		return nil
	default:
		return fmt.Errorf("unsupported output format %q (expected table, yaml, json, or env)", format)
	}
}

func writeNamedPort(w io.Writer, np model.NamedPort, format string, rawOnly bool) error {
	if rawOnly {
		fmt.Fprintf(w, "%d\n", np.Port)
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "table", "raw", "value":
		fmt.Fprintf(w, "%d\n", np.Port)
		return nil
	case "env", "dotenv":
		fmt.Fprintf(w, "%s=%d\n", toEnvPortKey(np.Name), np.Port)
		return nil
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(np)
	case "yaml", "yml":
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		defer enc.Close()
		return enc.Encode(np)
	default:
		return fmt.Errorf("unsupported output format %q (expected table, yaml, json, or env)", format)
	}
}

func toEnvPortKey(name string) string {
	var b strings.Builder
	prevUnderscore := false
	for _, r := range strings.ToUpper(strings.TrimSpace(name)) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	key := strings.Trim(b.String(), "_")
	if key == "" {
		return "PORT"
	}
	if strings.HasSuffix(key, "_PORT") || key == "PORT" {
		return key
	}
	return key + "_PORT"
}

func emptyDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

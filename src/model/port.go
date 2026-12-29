package model

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// DefaultGroup is used when no group is explicitly provided.
	DefaultGroup = "default"
	// MaxStandardPort is the highest standard TCP/UDP port number.
	MaxStandardPort = 65535
	// CurrentSchemaVersion is the schema version written to ports.yaml.
	CurrentSchemaVersion = 1
)

// Registry is the top-level structure persisted in ports.yaml.
type Registry struct {
	Version int     `yaml:"version" json:"version"`
	Entries []Entry `yaml:"entries" json:"entries"`
}

// Entry represents either a single-port definition or a multi-port application.
type Entry struct {
	Group     string      `yaml:"group" json:"group"`
	Name      string      `yaml:"name" json:"name"`
	Purpose   string      `yaml:"purpose,omitempty" json:"purpose,omitempty"`
	Port      int         `yaml:"port,omitempty" json:"port,omitempty"`
	PortRange *PortRange  `yaml:"port_range,omitempty" json:"port_range,omitempty"`
	Ports     []NamedPort `yaml:"ports,omitempty" json:"ports,omitempty"`
	AppPath   string      `yaml:"app_path,omitempty" json:"app_path,omitempty"`
}

// NamedPort represents a single named port within a multi-port application.
type NamedPort struct {
	Name    string `yaml:"name" json:"name"`
	Port    int    `yaml:"port" json:"port"`
	Purpose string `yaml:"purpose,omitempty" json:"purpose,omitempty"`
}

// PortRange represents an inclusive range of ports reserved for an application.
type PortRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// String returns the canonical "start-end" representation.
func (r PortRange) String() string {
	return fmt.Sprintf("%d-%d", r.Start, r.End)
}

// Contains reports whether port falls within the inclusive range [Start, End].
func (r PortRange) Contains(port int) bool {
	return port >= r.Start && port <= r.End
}

// Overlaps reports whether two inclusive ranges share at least one port.
func (r PortRange) Overlaps(other PortRange) bool {
	return r.Start <= other.End && other.Start <= r.End
}

// Validate checks that the port range is well-formed.
func (r PortRange) Validate() error {
	if r.Start <= 0 || r.End <= 0 {
		return fmt.Errorf("port range %d-%d must use positive port numbers", r.Start, r.End)
	}
	if r.Start > r.End {
		return fmt.Errorf("invalid port range %d-%d: start must be <= end", r.Start, r.End)
	}
	return nil
}

// MarshalYAML encodes PortRange cleanly as "start-end".
func (r PortRange) MarshalYAML() (any, error) {
	return r.String(), nil
}

// UnmarshalYAML decodes PortRange from either "start-end" string or {start, end} mapping.
func (r *PortRange) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		parsed, err := ParsePortRange(value.Value)
		if err != nil {
			return err
		}
		*r = *parsed
		return nil
	}
	var raw struct {
		Start int `yaml:"start"`
		End   int `yaml:"end"`
	}
	if err := value.Decode(&raw); err != nil {
		return fmt.Errorf("invalid port_range: %w", err)
	}
	pr := PortRange{Start: raw.Start, End: raw.End}
	if err := pr.Validate(); err != nil {
		return err
	}
	*r = pr
	return nil
}

// ParsePortRange parses a "start-end" string into a validated PortRange.
func ParsePortRange(raw string) (*PortRange, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("port range cannot be empty")
	}
	parts := strings.Split(raw, "-")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid port range %q: expected format start-end (e.g. 68000-68999)", raw)
	}
	start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, fmt.Errorf("invalid port range start in %q: %w", raw, err)
	}
	end, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, fmt.Errorf("invalid port range end in %q: %w", raw, err)
	}
	pr := &PortRange{Start: start, End: end}
	if err := pr.Validate(); err != nil {
		return nil, err
	}
	return pr, nil
}

// ParseNamedPorts parses one or more named-port specifications.
// Supported forms per item (comma-separated or separate slice elements):
//   - "Backend=68100"
//   - "Backend = 68100"
//   - "Backend=68100:REST API"
func ParseNamedPorts(specs []string) ([]NamedPort, error) {
	var result []NamedPort
	seen := make(map[string]struct{})

	for _, raw := range specs {
		for _, token := range strings.Split(raw, ",") {
			token = strings.TrimSpace(token)
			if token == "" {
				continue
			}
			eqIdx := strings.Index(token, "=")
			if eqIdx <= 0 {
				return nil, fmt.Errorf("invalid named port %q: expected Name=Port or Name=Port:Purpose", token)
			}
			name := strings.TrimSpace(token[:eqIdx])
			rhs := strings.TrimSpace(token[eqIdx+1:])
			if name == "" || rhs == "" {
				return nil, fmt.Errorf("invalid named port %q: expected Name=Port or Name=Port:Purpose", token)
			}

			var portStr, purpose string
			if colonIdx := strings.Index(rhs, ":"); colonIdx >= 0 {
				portStr = strings.TrimSpace(rhs[:colonIdx])
				purpose = strings.TrimSpace(rhs[colonIdx+1:])
			} else {
				portStr = rhs
			}

			portNum, err := strconv.Atoi(portStr)
			if err != nil || portNum <= 0 {
				return nil, fmt.Errorf("invalid port number %q for named port %q: must be a positive integer", portStr, name)
			}

			key := strings.ToLower(name)
			if _, dup := seen[key]; dup {
				return nil, fmt.Errorf("duplicate named port %q in input", name)
			}
			seen[key] = struct{}{}

			result = append(result, NamedPort{
				Name:    name,
				Port:    portNum,
				Purpose: purpose,
			})
		}
	}

	return result, nil
}

// SplitGroupName resolves group and name from flags/shorthand.
// If group is empty and name contains "/", it splits on the first "/".
// If group is still empty, DefaultGroup is used.
func SplitGroupName(group, name string) (string, string) {
	group = strings.TrimSpace(group)
	name = strings.TrimSpace(name)
	if group == "" {
		if idx := strings.Index(name, "/"); idx > 0 && idx < len(name)-1 {
			group = strings.TrimSpace(name[:idx])
			name = strings.TrimSpace(name[idx+1:])
		}
	}
	if group == "" {
		group = DefaultGroup
	}
	return group, name
}

// ID returns the canonical "group/name" identifier.
func (e Entry) ID() string {
	return e.Group + "/" + e.Name
}

// IsMultiPort reports whether this entry is a multi-port application
// (has a port range or named ports).
func (e Entry) IsMultiPort() bool {
	return e.PortRange != nil || len(e.Ports) > 0
}

// AllPorts returns all concrete port numbers explicitly assigned to this entry, sorted ascending.
func (e Entry) AllPorts() []int {
	var ports []int
	if e.Port > 0 {
		ports = append(ports, e.Port)
	}
	for _, np := range e.Ports {
		if np.Port > 0 {
			ports = append(ports, np.Port)
		}
	}
	sort.Ints(ports)
	return ports
}

// OwnsPort reports whether this entry directly assigns the given port or reserves it in its range.
func (e Entry) OwnsPort(port int) bool {
	if e.Port == port {
		return true
	}
	for _, np := range e.Ports {
		if np.Port == port {
			return true
		}
	}
	if e.PortRange != nil && e.PortRange.Contains(port) {
		return true
	}
	return false
}

// NonStandardPortWarnings returns warnings for any port numbers > 65535.
func (e Entry) NonStandardPortWarnings() []string {
	var warnings []string
	if e.Port > MaxStandardPort {
		warnings = append(warnings, fmt.Sprintf("port %d on %s exceeds standard TCP/UDP range (1-%d)", e.Port, e.ID(), MaxStandardPort))
	}
	if e.PortRange != nil && (e.PortRange.Start > MaxStandardPort || e.PortRange.End > MaxStandardPort) {
		warnings = append(warnings, fmt.Sprintf("port range %s on %s exceeds standard TCP/UDP range (1-%d)", e.PortRange.String(), e.ID(), MaxStandardPort))
	}
	for _, np := range e.Ports {
		if np.Port > MaxStandardPort && (e.PortRange == nil || !e.PortRange.Contains(np.Port)) {
			warnings = append(warnings, fmt.Sprintf("port %d (%s) on %s exceeds standard TCP/UDP range (1-%d)", np.Port, np.Name, e.ID(), MaxStandardPort))
		}
	}
	return warnings
}

// Validate validates an Entry's internal consistency.
func (e *Entry) Validate() error {
	e.Group = strings.TrimSpace(e.Group)
	e.Name = strings.TrimSpace(e.Name)
	e.Purpose = strings.TrimSpace(e.Purpose)
	e.AppPath = strings.TrimSpace(e.AppPath)

	if e.Group == "" {
		e.Group = DefaultGroup
	}
	if e.Name == "" {
		return errors.New("entry name is required")
	}

	hasSingle := e.Port != 0
	hasMulti := e.PortRange != nil || len(e.Ports) > 0

	if !hasSingle && !hasMulti {
		return fmt.Errorf("entry %s must specify either a single port, a port range, or named ports", e.ID())
	}
	if hasSingle && hasMulti {
		return fmt.Errorf("entry %s cannot mix a single port with port_range or named ports", e.ID())
	}

	if hasSingle && e.Port <= 0 {
		return fmt.Errorf("entry %s: port must be a positive integer, got %d", e.ID(), e.Port)
	}

	if e.PortRange != nil {
		if err := e.PortRange.Validate(); err != nil {
			return fmt.Errorf("entry %s: %w", e.ID(), err)
		}
	}

	seenNames := make(map[string]struct{}, len(e.Ports))
	seenPorts := make(map[int]string, len(e.Ports))
	for i := range e.Ports {
		e.Ports[i].Name = strings.TrimSpace(e.Ports[i].Name)
		e.Ports[i].Purpose = strings.TrimSpace(e.Ports[i].Purpose)
		np := e.Ports[i]
		if np.Name == "" {
			return fmt.Errorf("entry %s: named port name cannot be empty", e.ID())
		}
		if np.Port <= 0 {
			return fmt.Errorf("entry %s: named port %q must be a positive integer, got %d", e.ID(), np.Name, np.Port)
		}
		nameKey := strings.ToLower(np.Name)
		if _, dup := seenNames[nameKey]; dup {
			return fmt.Errorf("entry %s: duplicate named port %q", e.ID(), np.Name)
		}
		seenNames[nameKey] = struct{}{}

		if existing, dup := seenPorts[np.Port]; dup {
			return fmt.Errorf("entry %s: port %d is assigned to both %q and %q", e.ID(), np.Port, existing, np.Name)
		}
		seenPorts[np.Port] = np.Name

		if e.PortRange != nil && !e.PortRange.Contains(np.Port) {
			return fmt.Errorf("entry %s: named port %s=%d is outside port range %s", e.ID(), np.Name, np.Port, e.PortRange.String())
		}
	}

	return nil
}

// ValidateConflict checks whether candidate conflicts with any existing entry (excluding skipIndex).
func ValidateConflict(entries []Entry, candidate Entry, skipIndex int) error {
	candGroup := strings.ToLower(candidate.Group)
	candName := strings.ToLower(candidate.Name)

	for i, existing := range entries {
		if i == skipIndex {
			continue
		}
		if strings.ToLower(existing.Group) == candGroup && strings.ToLower(existing.Name) == candName {
			return fmt.Errorf("entry %s already exists", existing.ID())
		}

		// Range vs Range overlap
		if candidate.PortRange != nil && existing.PortRange != nil {
			if candidate.PortRange.Overlaps(*existing.PortRange) {
				return fmt.Errorf("port range %s overlaps with %s (%s)", candidate.PortRange.String(), existing.ID(), existing.PortRange.String())
			}
		}

		// Candidate concrete ports vs Existing concrete ports & range
		for _, p := range candidate.AllPorts() {
			if existing.Port == p {
				return fmt.Errorf("port %d is already assigned to %s", p, existing.ID())
			}
			for _, np := range existing.Ports {
				if np.Port == p {
					return fmt.Errorf("port %d is already assigned to %s (%s)", p, existing.ID(), np.Name)
				}
			}
			if existing.PortRange != nil && existing.PortRange.Contains(p) {
				return fmt.Errorf("port %d falls within reserved range %s of %s", p, existing.PortRange.String(), existing.ID())
			}
		}

		// Candidate range vs Existing concrete ports
		if candidate.PortRange != nil {
			for _, p := range existing.AllPorts() {
				if candidate.PortRange.Contains(p) {
					return fmt.Errorf("port range %s conflicts with port %d already assigned to %s", candidate.PortRange.String(), p, existing.ID())
				}
			}
		}
	}
	return nil
}

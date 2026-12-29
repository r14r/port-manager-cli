package store

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/port-manager/port-manager-cli/src/model"
)

// ErrNotFound is returned when a requested entry or named port cannot be found.
var ErrNotFound = errors.New("not found")

// Store manages persistence and operations on ports.yaml.
type Store struct {
	path string
}

// New creates a new YAML Store bound to the given file path.
func New(path string) *Store {
	return &Store{path: path}
}

// Path returns the underlying ports.yaml file path.
func (s *Store) Path() string {
	return s.path
}

// Exists reports whether the backing ports.yaml file currently exists on disk.
func (s *Store) Exists() bool {
	_, err := os.Stat(s.path)
	return err == nil
}

// Load reads and parses ports.yaml. If the file does not exist yet, an empty Registry is returned.
func (s *Store) Load() (*model.Registry, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &model.Registry{
				Version: model.CurrentSchemaVersion,
				Entries: []model.Entry{},
			}, nil
		}
		return nil, fmt.Errorf("failed to read %s: %w", s.path, err)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return &model.Registry{
			Version: model.CurrentSchemaVersion,
			Entries: []model.Entry{},
		}, nil
	}

	var reg model.Registry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", s.path, err)
	}
	if reg.Version == 0 {
		reg.Version = model.CurrentSchemaVersion
	}
	if reg.Entries == nil {
		reg.Entries = []model.Entry{}
	}
	for i := range reg.Entries {
		if strings.TrimSpace(reg.Entries[i].Group) == "" {
			reg.Entries[i].Group = model.DefaultGroup
		}
	}
	return &reg, nil
}

// Save writes the registry atomically to ports.yaml with clean 2-space YAML formatting.
func (s *Store) Save(reg *model.Registry) error {
	if reg.Version == 0 {
		reg.Version = model.CurrentSchemaVersion
	}

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory %s (check permissions or run with appropriate privileges): %w", dir, err)
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(reg); err != nil {
		return fmt.Errorf("failed to encode YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("failed to finalize YAML encoding: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".ports-*.yaml.tmp")
	if err != nil {
		return fmt.Errorf("failed to write config in %s (check directory permissions): %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(buf.Bytes()); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write temporary file: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to set file permissions: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close temporary file: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("failed to update %s: %w", s.path, err)
	}
	cleanup = false
	return nil
}

// Target locates an existing entry by group/name or by port number.
type Target struct {
	Group string
	Name  string
	Port  int
}

// ListFilter filters entries returned by List.
type ListFilter struct {
	Group  string
	Name   string
	Port   int
	Path   string
	Search string
	SortBy string // "group" (default), "name", "port"
}

// UpdatePatch specifies modifications to apply to an existing entry.
type UpdatePatch struct {
	NewGroup     *string
	NewName      *string
	Purpose      *string
	AppPath      *string
	Port         *int
	PortRange    *model.PortRange
	ClearRange   bool
	UpsertPorts  []model.NamedPort
	RemovePorts  []string
	ReplacePorts bool
}

// PortMatch describes how a port relates to a registered entry.
type PortMatch struct {
	Entry     model.Entry
	MatchType string // "port", "named_port", "range"
	PortName  string // populated when MatchType == "named_port"
}

// List returns entries matching the filter, sorted according to filter.SortBy.
func (s *Store) List(filter ListFilter) ([]model.Entry, error) {
	reg, err := s.Load()
	if err != nil {
		return nil, err
	}

	var out []model.Entry
	for _, e := range reg.Entries {
		if !matchesFilter(e, filter) {
			continue
		}
		out = append(out, e)
	}

	sortEntries(out, filter.SortBy)
	return out, nil
}

// Get finds a single entry matching target.
func (s *Store) Get(target Target) (model.Entry, error) {
	reg, err := s.Load()
	if err != nil {
		return model.Entry{}, err
	}
	idx, err := findEntryIndex(reg.Entries, target)
	if err != nil {
		return model.Entry{}, err
	}
	return reg.Entries[idx], nil
}

// FindByPort returns all entries that directly use or reserve the given port.
func (s *Store) FindByPort(port int) ([]PortMatch, error) {
	reg, err := s.Load()
	if err != nil {
		return nil, err
	}
	var matches []PortMatch
	for _, e := range reg.Entries {
		if e.Port == port {
			matches = append(matches, PortMatch{Entry: e, MatchType: "port"})
			continue
		}
		matchedNamed := false
		for _, np := range e.Ports {
			if np.Port == port {
				matches = append(matches, PortMatch{Entry: e, MatchType: "named_port", PortName: np.Name})
				matchedNamed = true
				break
			}
		}
		if matchedNamed {
			continue
		}
		if e.PortRange != nil && e.PortRange.Contains(port) {
			matches = append(matches, PortMatch{Entry: e, MatchType: "range"})
		}
	}
	return matches, nil
}

// FindRangeConflicts returns all entries overlapping the given range.
func (s *Store) FindRangeConflicts(pr model.PortRange) ([]model.Entry, error) {
	reg, err := s.Load()
	if err != nil {
		return nil, err
	}
	var conflicts []model.Entry
	for _, e := range reg.Entries {
		if e.PortRange != nil && e.PortRange.Overlaps(pr) {
			conflicts = append(conflicts, e)
			continue
		}
		for _, p := range e.AllPorts() {
			if pr.Contains(p) {
				conflicts = append(conflicts, e)
				break
			}
		}
	}
	return conflicts, nil
}

// Add validates and appends a new entry to ports.yaml.
func (s *Store) Add(entry model.Entry) (model.Entry, error) {
	if err := entry.Validate(); err != nil {
		return model.Entry{}, err
	}
	sortNamedPorts(entry.Ports)

	reg, err := s.Load()
	if err != nil {
		return model.Entry{}, err
	}
	if err := model.ValidateConflict(reg.Entries, entry, -1); err != nil {
		return model.Entry{}, err
	}

	reg.Entries = append(reg.Entries, entry)
	sortEntries(reg.Entries, "group")

	if err := s.Save(reg); err != nil {
		return model.Entry{}, err
	}
	return entry, nil
}

// Update modifies an existing entry in place and persists changes.
func (s *Store) Update(target Target, patch UpdatePatch) (model.Entry, error) {
	reg, err := s.Load()
	if err != nil {
		return model.Entry{}, err
	}
	idx, err := findEntryIndex(reg.Entries, target)
	if err != nil {
		return model.Entry{}, err
	}

	updated := cloneEntry(reg.Entries[idx])

	if patch.NewGroup != nil {
		g := strings.TrimSpace(*patch.NewGroup)
		if g == "" {
			g = model.DefaultGroup
		}
		updated.Group = g
	}
	if patch.NewName != nil {
		updated.Name = strings.TrimSpace(*patch.NewName)
	}
	if patch.Purpose != nil {
		updated.Purpose = strings.TrimSpace(*patch.Purpose)
	}
	if patch.AppPath != nil {
		updated.AppPath = strings.TrimSpace(*patch.AppPath)
	}

	// Switching/updating single port vs multi-port
	if patch.Port != nil {
		if patch.PortRange != nil || len(patch.UpsertPorts) > 0 || patch.ReplacePorts {
			return model.Entry{}, errors.New("cannot combine single --port with --range or --ports in the same update")
		}
		updated.Port = *patch.Port
		updated.PortRange = nil
		updated.Ports = nil
	} else {
		if patch.ClearRange {
			updated.PortRange = nil
		}
		if patch.PortRange != nil {
			pr := *patch.PortRange
			updated.PortRange = &pr
			updated.Port = 0
		}
		if patch.ReplacePorts {
			updated.Ports = append([]model.NamedPort(nil), patch.UpsertPorts...)
			updated.Port = 0
		} else {
			if len(patch.RemovePorts) > 0 {
				var err error
				updated.Ports, err = removeNamedPorts(updated.Ports, patch.RemovePorts)
				if err != nil {
					return model.Entry{}, err
				}
			}
			if len(patch.UpsertPorts) > 0 {
				updated.Ports = upsertNamedPorts(updated.Ports, patch.UpsertPorts)
				updated.Port = 0
			}
		}
	}

	if err := updated.Validate(); err != nil {
		return model.Entry{}, err
	}
	sortNamedPorts(updated.Ports)

	if err := model.ValidateConflict(reg.Entries, updated, idx); err != nil {
		return model.Entry{}, err
	}

	reg.Entries[idx] = updated
	sortEntries(reg.Entries, "group")

	if err := s.Save(reg); err != nil {
		return model.Entry{}, err
	}
	return updated, nil
}

// Delete removes either an entire entry or (when portName != "") a single named port from a multi-port entry.
func (s *Store) Delete(target Target, portName string) (model.Entry, error) {
	reg, err := s.Load()
	if err != nil {
		return model.Entry{}, err
	}
	idx, err := findEntryIndex(reg.Entries, target)
	if err != nil {
		return model.Entry{}, err
	}

	existing := cloneEntry(reg.Entries[idx])
	portName = strings.TrimSpace(portName)

	if portName != "" {
		if !existing.IsMultiPort() {
			return model.Entry{}, fmt.Errorf("entry %s is a single-port entry and has no named ports", existing.ID())
		}
		remaining, err := removeNamedPorts(existing.Ports, []string{portName})
		if err != nil {
			return model.Entry{}, err
		}
		existing.Ports = remaining
		if err := existing.Validate(); err != nil {
			return model.Entry{}, fmt.Errorf("cannot remove last named port %q from %s without a port_range (delete the entry instead): %w", portName, existing.ID(), err)
		}
		reg.Entries[idx] = existing
		if err := s.Save(reg); err != nil {
			return model.Entry{}, err
		}
		return existing, nil
	}

	reg.Entries = append(reg.Entries[:idx], reg.Entries[idx+1:]...)
	if err := s.Save(reg); err != nil {
		return model.Entry{}, err
	}
	return existing, nil
}

func findEntryIndex(entries []model.Entry, target Target) (int, error) {
	if target.Port > 0 {
		var matches []int
		for i, e := range entries {
			if e.Port == target.Port {
				matches = append(matches, i)
				continue
			}
			for _, np := range e.Ports {
				if np.Port == target.Port {
					matches = append(matches, i)
					break
				}
			}
		}
		if len(matches) == 0 {
			// Fall back to range match if no concrete port matched
			for i, e := range entries {
				if e.PortRange != nil && e.PortRange.Contains(target.Port) {
					matches = append(matches, i)
				}
			}
		}
		if len(matches) == 0 {
			return -1, fmt.Errorf("no entry found for port %d: %w", target.Port, ErrNotFound)
		}
		if len(matches) > 1 {
			return -1, fmt.Errorf("multiple entries match port %d; specify group and name", target.Port)
		}
		return matches[0], nil
	}

	name := strings.TrimSpace(target.Name)
	group := strings.TrimSpace(target.Group)
	if name == "" {
		return -1, errors.New("target requires either a name (or group/name) or --port")
	}

	// If group is explicitly given or name contains "/", do exact group+name match.
	if group != "" || strings.Contains(name, "/") {
		g, n := model.SplitGroupName(group, name)
		for i, e := range entries {
			if strings.EqualFold(e.Group, g) && strings.EqualFold(e.Name, n) {
				return i, nil
			}
		}
		return -1, fmt.Errorf("entry %s/%s: %w", g, n, ErrNotFound)
	}

	// Otherwise, try default group first; if not found, match unique name across all groups.
	var matches []int
	for i, e := range entries {
		if strings.EqualFold(e.Name, name) {
			if strings.EqualFold(e.Group, model.DefaultGroup) {
				return i, nil
			}
			matches = append(matches, i)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		var ids []string
		for _, i := range matches {
			ids = append(ids, entries[i].ID())
		}
		return -1, fmt.Errorf("ambiguous name %q matches multiple entries (%s); specify --group or group/name", name, strings.Join(ids, ", "))
	}
	return -1, fmt.Errorf("entry %q: %w", name, ErrNotFound)
}

func matchesFilter(e model.Entry, f ListFilter) bool {
	if f.Group != "" && !strings.EqualFold(e.Group, strings.TrimSpace(f.Group)) {
		return false
	}
	if f.Name != "" {
		q := strings.ToLower(strings.TrimSpace(f.Name))
		if !strings.Contains(strings.ToLower(e.Name), q) && !strings.Contains(strings.ToLower(e.ID()), q) {
			return false
		}
	}
	if f.Port > 0 && !e.OwnsPort(f.Port) {
		return false
	}
	if f.Path != "" {
		if !strings.Contains(strings.ToLower(e.AppPath), strings.ToLower(strings.TrimSpace(f.Path))) {
			return false
		}
	}
	if f.Search != "" {
		q := strings.ToLower(strings.TrimSpace(f.Search))
		haystack := []string{e.Group, e.Name, e.Purpose, e.AppPath}
		if e.Port > 0 {
			haystack = append(haystack, fmt.Sprintf("%d", e.Port))
		}
		if e.PortRange != nil {
			haystack = append(haystack, e.PortRange.String())
		}
		for _, np := range e.Ports {
			haystack = append(haystack, np.Name, fmt.Sprintf("%d", np.Port), np.Purpose)
		}
		matched := false
		for _, h := range haystack {
			if strings.Contains(strings.ToLower(h), q) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func sortEntries(entries []model.Entry, sortBy string) {
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "name":
		sort.Slice(entries, func(i, j int) bool {
			ni, nj := strings.ToLower(entries[i].Name), strings.ToLower(entries[j].Name)
			if ni != nj {
				return ni < nj
			}
			return strings.ToLower(entries[i].Group) < strings.ToLower(entries[j].Group)
		})
	case "port":
		sort.Slice(entries, func(i, j int) bool {
			pi, pj := firstPort(entries[i]), firstPort(entries[j])
			if pi != pj {
				return pi < pj
			}
			return strings.ToLower(entries[i].ID()) < strings.ToLower(entries[j].ID())
		})
	default: // "group"
		sort.Slice(entries, func(i, j int) bool {
			gi, gj := strings.ToLower(entries[i].Group), strings.ToLower(entries[j].Group)
			if gi != gj {
				return gi < gj
			}
			return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
		})
	}
}

func firstPort(e model.Entry) int {
	if e.Port > 0 {
		return e.Port
	}
	if e.PortRange != nil {
		return e.PortRange.Start
	}
	ports := e.AllPorts()
	if len(ports) > 0 {
		return ports[0]
	}
	return 0
}

func sortNamedPorts(ports []model.NamedPort) {
	sort.Slice(ports, func(i, j int) bool {
		if ports[i].Port != ports[j].Port {
			return ports[i].Port < ports[j].Port
		}
		return strings.ToLower(ports[i].Name) < strings.ToLower(ports[j].Name)
	})
}

func upsertNamedPorts(existing, incoming []model.NamedPort) []model.NamedPort {
	out := append([]model.NamedPort(nil), existing...)
	for _, inc := range incoming {
		replaced := false
		for i := range out {
			if strings.EqualFold(out[i].Name, inc.Name) {
				out[i].Name = inc.Name
				out[i].Port = inc.Port
				if inc.Purpose != "" {
					out[i].Purpose = inc.Purpose
				}
				replaced = true
				break
			}
		}
		if !replaced {
			out = append(out, inc)
		}
	}
	return out
}

func removeNamedPorts(existing []model.NamedPort, toRemove []string) ([]model.NamedPort, error) {
	removeSet := make(map[string]string)
	for _, raw := range toRemove {
		for _, tok := range strings.Split(raw, ",") {
			tok = strings.TrimSpace(tok)
			if tok != "" {
				removeSet[strings.ToLower(tok)] = tok
			}
		}
	}

	found := make(map[string]bool)
	var out []model.NamedPort
	for _, np := range existing {
		key := strings.ToLower(np.Name)
		if _, ok := removeSet[key]; ok {
			found[key] = true
			continue
		}
		out = append(out, np)
	}

	for key, orig := range removeSet {
		if !found[key] {
			return nil, fmt.Errorf("named port %q: %w", orig, ErrNotFound)
		}
	}
	return out, nil
}

func cloneEntry(e model.Entry) model.Entry {
	c := e
	if e.PortRange != nil {
		pr := *e.PortRange
		c.PortRange = &pr
	}
	if len(e.Ports) > 0 {
		c.Ports = append([]model.NamedPort(nil), e.Ports...)
	}
	return c
}

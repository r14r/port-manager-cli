package model

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParsePortRange(t *testing.T) {
	tests := []struct {
		raw     string
		want    PortRange
		wantErr bool
	}{
		{raw: "68000-68999", want: PortRange{Start: 68000, End: 68999}},
		{raw: " 8000 - 8099 ", want: PortRange{Start: 8000, End: 8099}},
		{raw: "3000-3000", want: PortRange{Start: 3000, End: 3000}},
		{raw: "9000-8000", wantErr: true},
		{raw: "0-100", wantErr: true},
		{raw: "abc-def", wantErr: true},
		{raw: "8000", wantErr: true},
		{raw: "", wantErr: true},
	}

	for _, tc := range tests {
		got, err := ParsePortRange(tc.raw)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParsePortRange(%q): expected error, got %+v", tc.raw, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParsePortRange(%q): unexpected error: %v", tc.raw, err)
			continue
		}
		if *got != tc.want {
			t.Errorf("ParsePortRange(%q) = %+v, want %+v", tc.raw, *got, tc.want)
		}
	}
}

func TestParseNamedPorts(t *testing.T) {
	specs := []string{
		"Backend = 68100, Frontend=68000:Web UI",
		"Ollama=68434",
	}
	got, err := ParseNamedPorts(specs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 named ports, got %d", len(got))
	}
	if got[0].Name != "Backend" || got[0].Port != 68100 || got[0].Purpose != "" {
		t.Errorf("unexpected port[0]: %+v", got[0])
	}
	if got[1].Name != "Frontend" || got[1].Port != 68000 || got[1].Purpose != "Web UI" {
		t.Errorf("unexpected port[1]: %+v", got[1])
	}
	if got[2].Name != "Ollama" || got[2].Port != 68434 {
		t.Errorf("unexpected port[2]: %+v", got[2])
	}

	if _, err := ParseNamedPorts([]string{"Backend=68100", "backend=68101"}); err == nil {
		t.Error("expected duplicate named port error")
	}
	if _, err := ParseNamedPorts([]string{"invalid"}); err == nil {
		t.Error("expected invalid syntax error")
	}
}

func TestSplitGroupName(t *testing.T) {
	g, n := SplitGroupName("", "Linedance/20_APPS_Web")
	if g != "Linedance" || n != "20_APPS_Web" {
		t.Fatalf("got (%q, %q), want (Linedance, 20_APPS_Web)", g, n)
	}
	g, n = SplitGroupName("infra", "postgres")
	if g != "infra" || n != "postgres" {
		t.Fatalf("got (%q, %q), want (infra, postgres)", g, n)
	}
	g, n = SplitGroupName("", "redis")
	if g != DefaultGroup || n != "redis" {
		t.Fatalf("got (%q, %q), want (%q, redis)", g, n, DefaultGroup)
	}
}

func TestEntryValidateAndConflicts(t *testing.T) {
	app := Entry{
		Group:     "Linedance",
		Name:      "20_APPS_Web",
		Purpose:   "Web stack",
		AppPath:   "/apps/linedance/web",
		PortRange: &PortRange{Start: 68000, End: 68999},
		Ports: []NamedPort{
			{Name: "Frontend", Port: 68000},
			{Name: "Backend", Port: 68100},
			{Name: "Ollama", Port: 68434},
		},
	}
	if err := app.Validate(); err != nil {
		t.Fatalf("expected valid multi-port app, got %v", err)
	}

	// Out-of-range named port
	badApp := app
	badApp.Ports = []NamedPort{{Name: "Outside", Port: 69000}}
	if err := badApp.Validate(); err == nil || !strings.Contains(err.Error(), "outside port range") {
		t.Fatalf("expected out-of-range error, got %v", err)
	}

	// Conflict with reserved range
	existing := []Entry{app}
	singleInRange := Entry{Group: "other", Name: "svc", Port: 68500}
	if err := ValidateConflict(existing, singleInRange, -1); err == nil {
		t.Fatal("expected conflict when port falls inside existing reserved range")
	}

	// Overlapping range
	overlapApp := Entry{Group: "other", Name: "app2", PortRange: &PortRange{Start: 68900, End: 69500}}
	if err := ValidateConflict(existing, overlapApp, -1); err == nil {
		t.Fatal("expected conflict for overlapping port ranges")
	}

	// Non-overlapping entry succeeds
	okEntry := Entry{Group: "infra", Name: "postgres", Port: 5432}
	if err := ValidateConflict(existing, okEntry, -1); err != nil {
		t.Fatalf("expected no conflict, got %v", err)
	}
}

func TestPortRangeYAMLRoundTrip(t *testing.T) {
	in := Entry{
		Group:     "Linedance",
		Name:      "20_APPS_Web",
		PortRange: &PortRange{Start: 68000, End: 68999},
	}
	data, err := yaml.Marshal(in)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	if !strings.Contains(string(data), "port_range: 68000-68999") {
		t.Fatalf("expected compact string port_range in YAML, got:\n%s", string(data))
	}

	var out Entry
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if out.PortRange == nil || *out.PortRange != *in.PortRange {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", out.PortRange, in.PortRange)
	}
}

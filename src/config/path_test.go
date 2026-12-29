package config

import (
	"path/filepath"
	"testing"
)

func TestResolvePortsFileFromExecutable(t *testing.T) {
	tests := []struct {
		name    string
		exePath string
		want    string
	}{
		{
			name:    "usr local bin install",
			exePath: "/usr/local/bin/port-manager",
			want:    filepath.Join("/usr/local", "etc", "port-manager", "ports.yaml"),
		},
		{
			name:    "homebrew bin install",
			exePath: "/opt/homebrew/bin/port-manager",
			want:    filepath.Join("/opt/homebrew", "etc", "port-manager", "ports.yaml"),
		},
		{
			name:    "user local bin install",
			exePath: "/Users/alice/.local/bin/port-manager",
			want:    filepath.Join("/Users/alice/.local", "etc", "port-manager", "ports.yaml"),
		},
		{
			name:    "standalone directory install",
			exePath: "/opt/port-manager/port-manager",
			want:    filepath.Join("/opt/port-manager", "etc", "port-manager", "ports.yaml"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolvePortsFileFromExecutable(tc.exePath)
			if got != tc.want {
				t.Fatalf("ResolvePortsFileFromExecutable(%q) = %q, want %q", tc.exePath, got, tc.want)
			}
		})
	}
}

func TestResolvePortsFilePrecedence(t *testing.T) {
	t.Setenv(EnvConfigPath, "/tmp/env-ports.yaml")

	got, err := ResolvePortsFile("/tmp/flag-ports.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/tmp/flag-ports.yaml" {
		t.Fatalf("expected flag override, got %q", got)
	}

	got, err = ResolvePortsFile("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/tmp/env-ports.yaml" {
		t.Fatalf("expected env override, got %q", got)
	}
}

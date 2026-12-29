package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// EnvConfigPath overrides the default ports.yaml path when set.
	EnvConfigPath = "PORT_MANAGER_CONFIG"
	// DefaultConfigSubdir is the directory under <prefix>/etc.
	DefaultConfigSubdir = "port-manager"
	// DefaultPortsFilename is the YAML registry filename.
	DefaultPortsFilename = "ports.yaml"
)

// ResolvePortsFile determines the path to ports.yaml in priority order:
//  1. Explicit flag override (--config)
//  2. Environment variable (PORT_MANAGER_CONFIG)
//  3. Relative to the executable's installation folder:
//     <prefix>/bin/port-manager -> <prefix>/etc/port-manager/ports.yaml
//     (e.g. /usr/local/bin/port-manager -> /usr/local/etc/port-manager/ports.yaml)
func ResolvePortsFile(flagOverride string) (string, error) {
	if p := strings.TrimSpace(flagOverride); p != "" {
		return filepath.Clean(p), nil
	}
	if p := strings.TrimSpace(os.Getenv(EnvConfigPath)); p != "" {
		return filepath.Clean(p), nil
	}
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to locate executable path: %w", err)
	}
	return ResolvePortsFileFromExecutable(exePath), nil
}

// ResolvePortsFileFromExecutable computes the ports.yaml path relative to exePath.
// If the binary lives in a "bin" directory (such as /usr/local/bin/port-manager),
// it maps to <parent>/etc/port-manager/ports.yaml (/usr/local/etc/port-manager/ports.yaml).
// Otherwise it maps to <exeDir>/etc/port-manager/ports.yaml.
func ResolvePortsFileFromExecutable(exePath string) string {
	cleanExe := filepath.Clean(exePath)
	exeDir := filepath.Dir(cleanExe)
	var prefix string
	if filepath.Base(exeDir) == "bin" {
		prefix = filepath.Dir(exeDir)
	} else {
		prefix = exeDir
	}
	return filepath.Join(prefix, "etc", DefaultConfigSubdir, DefaultPortsFilename)
}

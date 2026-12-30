package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/port-manager/port-manager-cli/src/model"
	"github.com/port-manager/port-manager-cli/src/scanner"
)

func runCLI(t *testing.T, configPath string, args ...string) (string, string, error) {
	t.Helper()
	cmd := NewRootCmd("test-version")
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	fullArgs := append([]string{"--config", configPath}, args...)
	cmd.SetArgs(fullArgs)
	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestCLIFullWorkflow(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "etc", "port-manager", "ports.yaml")

	// 1. Add a single-port definition
	out, _, err := runCLI(t, cfg, "add",
		"--group", "infra",
		"--name", "postgres",
		"--port", "5432",
		"--purpose", "Local Postgres",
		"--path", "/usr/local/var/postgres",
	)
	if err != nil {
		t.Fatalf("add single port failed: %v", err)
	}
	if !strings.Contains(out, "Added infra/postgres") {
		t.Fatalf("unexpected add output:\n%s", out)
	}

	// 2. Add the multi-port Demos/Advanced example
	out, stderr, err := runCLI(t, cfg, "add", "Demos/Advanced",
		"--range", "68000-68999",
		"--ports", "Backend = 68100, Frontend=68000, Ollama=68434",
		"--purpose", "Full-Stack AI App",
		"--path", "./Demos/Advanced",
	)
	if err != nil {
		t.Fatalf("add multi-port app failed: %v (stderr: %s)", err, stderr)
	}
	if !strings.Contains(out, "Added Demos/Advanced") || !strings.Contains(out, "68000-68999") {
		t.Fatalf("unexpected multi-port add output:\n%s", out)
	}
	if !strings.Contains(stderr, "exceeds standard TCP/UDP range") {
		t.Fatalf("expected non-standard port warning on stderr, got: %q", stderr)
	}

	// 3. List (table, flat, and json)
	out, _, err = runCLI(t, cfg, "list")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	for _, want := range []string{"infra", "postgres", "5432", "Demos", "Advanced", "68000-68999", "Frontend=68000", "Backend=68100", "Ollama=68434"} {
		if !strings.Contains(out, want) {
			t.Errorf("list output missing %q:\n%s", want, out)
		}
	}

	out, _, err = runCLI(t, cfg, "list", "--flat", "--sort", "port")
	if err != nil {
		t.Fatalf("list --flat failed: %v", err)
	}
	if !strings.Contains(out, "PORT NAME") || !strings.Contains(out, "Ollama") {
		t.Fatalf("unexpected flat list output:\n%s", out)
	}

	out, _, err = runCLI(t, cfg, "list", "-o", "json")
	if err != nil {
		t.Fatalf("list -o json failed: %v", err)
	}
	var entries []model.Entry
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, out)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries in JSON output, got %d", len(entries))
	}

	// 4. Check ports (allocated & free)
	if _, _, err := runCLI(t, cfg, "check", "68100"); err == nil {
		t.Fatal("expected check 68100 to report allocated")
	}
	if out, _, err := runCLI(t, cfg, "check", "9090"); err != nil || !strings.Contains(out, "available") {
		t.Fatalf("expected check 9090 available, got out=%q err=%v", out, err)
	}

	// 5. Update multi-port app
	out, _, err = runCLI(t, cfg, "update", "Demos/Advanced",
		"--ports", "Redis=68200:Cache,Backend=68101",
		"--remove-port", "Ollama",
	)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if !strings.Contains(out, "Redis") || !strings.Contains(out, "68101") || strings.Contains(out, "Ollama") {
		t.Fatalf("unexpected update output:\n%s", out)
	}

	// 6. Get by port, by named port, raw single port, and env format
	out, _, err = runCLI(t, cfg, "get", "--port", "68200")
	if err != nil || !strings.Contains(out, "Demos/Advanced") {
		t.Fatalf("get --port 68200 failed: out=%q err=%v", out, err)
	}
	out, _, err = runCLI(t, cfg, "get", "Demos/Advanced", "Backend")
	if err != nil || strings.TrimSpace(out) != "68101" {
		t.Fatalf("get named port positional failed: out=%q err=%v", out, err)
	}
	out, _, err = runCLI(t, cfg, "get", "-g", "Demos", "-n", "Advanced", "--port-name", "redis")
	if err != nil || strings.TrimSpace(out) != "68200" {
		t.Fatalf("get --port-name failed: out=%q err=%v", out, err)
	}
	out, _, err = runCLI(t, cfg, "get", "infra/postgres", "--raw")
	if err != nil || strings.TrimSpace(out) != "5432" {
		t.Fatalf("get --raw single port failed: out=%q err=%v", out, err)
	}
	out, _, err = runCLI(t, cfg, "get", "Demos/Advanced", "-o", "env")
	if err != nil || !strings.Contains(out, "FRONTEND_PORT=68000") || !strings.Contains(out, "BACKEND_PORT=68101") || !strings.Contains(out, "REDIS_PORT=68200") {
		t.Fatalf("get -o env failed: out=%q err=%v", out, err)
	}

	// 7. Delete single named port, then delete full entry
	out, _, err = runCLI(t, cfg, "delete", "Demos/Advanced", "--port-name", "Redis")
	if err != nil || !strings.Contains(out, "Removed named port") {
		t.Fatalf("delete --port-name failed: out=%q err=%v", out, err)
	}

	out, _, err = runCLI(t, cfg, "delete", "infra/postgres")
	if err != nil || !strings.Contains(out, "Deleted infra/postgres") {
		t.Fatalf("delete entry failed: out=%q err=%v", out, err)
	}

	// 8. Info command
	out, _, err = runCLI(t, cfg, "info")
	if err != nil || !strings.Contains(out, cfg) {
		t.Fatalf("info failed: out=%q err=%v", out, err)
	}
}

func TestCLIScanAndRegister(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "ports.yaml")
	projDir := filepath.Join(t.TempDir(), "Advanced")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projDir, ".env"), []byte("FRONTEND_PORT=68000\nBACKEND_PORT=68100\nOLLAMA_PORT=68434\n"), 0o644); err != nil {
		t.Fatalf("write .env: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "docker-compose.yaml"), []byte("services:\n  backend:\n    ports:\n      - \"68100:8000\"\n"), 0o644); err != nil {
		t.Fatalf("write compose: %v", err)
	}

	// Scan JSON output before registration
	out, _, err := runCLI(t, cfg, "scan", projDir, "-o", "json")
	if err != nil {
		t.Fatalf("scan -o json failed: %v", err)
	}
	var scanRes scanner.Result
	if err := json.Unmarshal([]byte(out), &scanRes); err != nil {
		t.Fatalf("invalid scan json: %v\n%s", err, out)
	}
	if len(scanRes.Findings) < 3 {
		t.Fatalf("expected >= 3 findings, got %+v", scanRes.Findings)
	}
	for _, f := range scanRes.Findings {
		if f.Status != "free" {
			t.Errorf("expected status free before registration, got %+v", f)
		}
	}

	// Register discovered ports directly via scan --register
	out, _, err = runCLI(t, cfg, "scan", projDir, "--register", "--group", "Demos", "--range", "68000-68999")
	if err != nil {
		t.Fatalf("scan --register failed: %v", err)
	}
	if !strings.Contains(out, "Registered Demos/Advanced") {
		t.Fatalf("unexpected register output:\n%s", out)
	}

	// Re-scan with --unregistered should now show no unregistered ports
	out, _, err = runCLI(t, cfg, "scan", projDir, "--unregistered")
	if err != nil {
		t.Fatalf("scan --unregistered failed: %v", err)
	}
	if !strings.Contains(out, "No port definitions found.") {
		t.Fatalf("expected all ports to be registered now, got:\n%s", out)
	}
}

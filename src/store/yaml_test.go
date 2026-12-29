package store

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/port-manager/port-manager-cli/src/model"
)

func TestStoreCRUDAndMultiPort(t *testing.T) {
	portsFile := filepath.Join(t.TempDir(), "etc", "port-manager", "ports.yaml")
	s := New(portsFile)

	// Load non-existent file returns empty registry
	reg, err := s.Load()
	if err != nil {
		t.Fatalf("Load on missing file failed: %v", err)
	}
	if len(reg.Entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(reg.Entries))
	}

	// Add single-port entry
	_, err = s.Add(model.Entry{
		Group:   "infra",
		Name:    "postgres",
		Purpose: "Local Postgres",
		Port:    5432,
		AppPath: "/usr/local/var/postgres",
	})
	if err != nil {
		t.Fatalf("Add single port failed: %v", err)
	}

	// Add multi-port app
	_, err = s.Add(model.Entry{
		Group:     "Linedance",
		Name:      "20_APPS_Web",
		Purpose:   "Linedance Web Platform",
		AppPath:   "/Projects/Linedance/20_APPS_Web",
		PortRange: &model.PortRange{Start: 68000, End: 68999},
		Ports: []model.NamedPort{
			{Name: "Backend", Port: 68100},
			{Name: "Frontend", Port: 68000},
			{Name: "Ollama", Port: 68434},
		},
	})
	if err != nil {
		t.Fatalf("Add multi-port app failed: %v", err)
	}

	// Duplicate port rejected
	if _, err := s.Add(model.Entry{Group: "other", Name: "dup", Port: 5432}); err == nil {
		t.Fatal("expected duplicate port error")
	}

	// Port inside Linedance reserved range rejected
	if _, err := s.Add(model.Entry{Group: "other", Name: "inrange", Port: 68555}); err == nil {
		t.Fatal("expected port-in-range conflict error")
	}

	// List & filter
	all, err := s.List(ListFilter{})
	if err != nil || len(all) != 2 {
		t.Fatalf("expected 2 entries, got %d (err=%v)", len(all), err)
	}
	byGroup, err := s.List(ListFilter{Group: "linedance"})
	if err != nil || len(byGroup) != 1 || byGroup[0].Name != "20_APPS_Web" {
		t.Fatalf("unexpected group filter result: %+v (err=%v)", byGroup, err)
	}
	byPort, err := s.List(ListFilter{Port: 68434})
	if err != nil || len(byPort) != 1 || byPort[0].ID() != "Linedance/20_APPS_Web" {
		t.Fatalf("unexpected port filter result: %+v (err=%v)", byPort, err)
	}

	// Update multi-port app: add Redis, modify Backend, remove Ollama
	updated, err := s.Update(Target{Name: "Linedance/20_APPS_Web"}, UpdatePatch{
		UpsertPorts: []model.NamedPort{
			{Name: "Redis", Port: 68200, Purpose: "Cache"},
			{Name: "Backend", Port: 68105},
		},
		RemovePorts: []string{"Ollama"},
	})
	if err != nil {
		t.Fatalf("Update multi-port app failed: %v", err)
	}
	if len(updated.Ports) != 3 {
		t.Fatalf("expected 3 named ports after update, got %+v", updated.Ports)
	}
	// Sorted by port: Frontend(68000), Backend(68105), Redis(68200)
	if updated.Ports[0].Name != "Frontend" || updated.Ports[1].Port != 68105 || updated.Ports[2].Name != "Redis" {
		t.Fatalf("unexpected named ports after update: %+v", updated.Ports)
	}

	// Delete a single named port
	afterPortDel, err := s.Delete(Target{Group: "Linedance", Name: "20_APPS_Web"}, "Redis")
	if err != nil {
		t.Fatalf("Delete named port failed: %v", err)
	}
	if len(afterPortDel.Ports) != 2 {
		t.Fatalf("expected 2 named ports remaining, got %+v", afterPortDel.Ports)
	}

	// Delete entire entry by port
	deleted, err := s.Delete(Target{Port: 5432}, "")
	if err != nil || deleted.ID() != "infra/postgres" {
		t.Fatalf("Delete by port failed: got %+v, err=%v", deleted, err)
	}

	// Verify missing entry returns ErrNotFound
	_, err = s.Get(Target{Name: "infra/postgres"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

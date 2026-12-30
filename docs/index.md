---
title: port-manager
permalink: /
---

`port-manager` is a fast, self-contained Go CLI for tracking and managing local port allocations across multiple single-port services and multi-port applications in a shared YAML registry.

![port-manager overview demo]({{ '/assets/images/demo-overview.gif' | relative_url }})

## Why port-manager

When running multiple local services, databases, frontends, APIs, and AI runtimes side by side, keeping track of which application owns which port—or which port range is reserved—quickly becomes error-prone. `port-manager` provides a single, globally addressable registry (`ports.yaml`) with built-in conflict detection.

### Key features

- **Global registry relative to installation** — Installing `port-manager` to `/usr/local/bin/port-manager` automatically resolves its registry at `/usr/local/etc/port-manager/ports.yaml`.
- **Structured port definitions** — Track `group`, `name`, `purpose`, `port`, and `app_path` for every service.
- **Multi-port applications** — Reserve a contiguous `port_range` (for example `68000-68999`) and assign multiple named ports (such as `Frontend=68000`, `Backend=68100`, `Ollama=68434`) under a single application entry.
- **Automatic conflict validation** — Prevents duplicate ports, overlapping ranges, and out-of-range named ports before writing to disk.
- **Atomic YAML persistence** — Updates `ports.yaml` via temporary file + atomic rename so the registry is never partially written.
- **Automatic project scanning** — Run `port-manager scan` to detect apps and ports across `.env`, `Dockerfile`, `docker-compose.yaml`/`compose.yaml`, Vue/Vite, Laravel, FastAPI, Go, Spring Boot, Nginx, and more.
- **Flexible output & filtering** — Filter by group, name, port, application path, or free-text search; output as aligned tables (grouped or `--flat`), YAML, or JSON.

## Quick start

### 1. Build and install

```bash
make build
sudo make install
```

Verify the resolved paths:

```bash
port-manager info
```

### 2. Register a single-port service

```bash
port-manager add \
  --group Demos \
  --name Basic \
  --port 8080 \
  --purpose "Basic Web Service" \
  --path ./Demos/Basic
```

### 3. Register a multi-port application

```bash
port-manager add Demos/Advanced \
  --range 68000-68999 \
  --ports "Backend=68100,Frontend=68000,Ollama=68434" \
  --purpose "Full-Stack AI App" \
  --path ./Demos/Advanced
```

### 4. Inspect your port registry

```bash
# Grouped overview
port-manager list

# Expanded view (one row per port), sorted by port number
port-manager list --flat --sort port
```

![port-manager list screenshot]({{ '/assets/images/screenshot-list.png' | relative_url }})

## Documentation guide

- [Installation]({{ '/installation/' | relative_url }}) — Build from source, install globally under `/usr/local`, or use a custom prefix.
- [Configuration]({{ '/configuration/' | relative_url }}) — Path resolution rules, environment overrides, and the `ports.yaml` schema.
- [CLI Commands]({{ '/commands/' | relative_url }}) — Complete reference for `list`, `add`, `update`, `delete`, `get`, `check`, `scan`, and `info`.
- [Multi-Port Apps]({{ '/multi-port-apps/' | relative_url }}) — Managing applications with reserved port ranges and named ports.
- [Workflow]({{ '/workflow/' | relative_url }}) — End-to-end guide from adding ports to using them in Docker, Laravel, and `.env`.
- [Examples]({{ '/examples/' | relative_url }}) — End-to-end example adding two groups (`Demos1`, `Demos2`) with 3 multi-port websites and retrieving their ports.

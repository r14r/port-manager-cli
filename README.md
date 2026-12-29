# port-manager

A Go CLI tool to manage local port allocations across multiple single-port services and multi-port applications in a global YAML registry.

![port-manager terminal demo](docs/assets/images/demo-overview.gif)

## Global Registry Resolution

`port-manager` resolves `ports.yaml` relative to its installation folder:

- **Install binary**: `/usr/local/bin/port-manager`
- **Ports registry**: `/usr/local/etc/port-manager/ports.yaml`

In general, any `<prefix>/bin/port-manager` automatically uses `<prefix>/etc/port-manager/ports.yaml`.

You can override the registry location at any time via:
1. `--config` / `-c <path>` flag
2. `PORT_MANAGER_CONFIG` environment variable

## Build & Install

Using `just` (recommended — run `just --list` for all Go, VHS, and Jekyll recipes) or `make`:

```bash
# Build ./bin/port-manager
just build        # or: make build

# Run unit & CLI tests
just test         # or: make test

# Install to /usr/local/bin/port-manager and initialize /usr/local/etc/port-manager/ports.yaml
sudo just install # or: sudo make install

# Or install to a custom prefix (e.g. ~/.local)
just install "$HOME/.local"

# Regenerate VHS terminal animations & screenshots (demo/*.tape)
just demos

# Build or preview the Jekyll documentation site under docs/
just docs-build
just docs-serve
```

## Screenshots & Terminal Demos

### Grouped & Flat Port Listing
![port-manager list screenshot](docs/assets/images/screenshot-list.png)

### Multi-Port Application Management
![port-manager multi-port demo](docs/assets/images/demo-multi-port.gif)

### Automatic Project Scanning (`port-manager scan`)
![port-manager scan demo](docs/assets/images/demo-scan.gif)
![port-manager scan screenshot](docs/assets/images/screenshot-scan.png)

## Usage

### Add a single-port service

```bash
port-manager add \
  --group infra \
  --name postgres \
  --port 5432 \
  --purpose "Local PostgreSQL database" \
  --path /usr/local/var/postgres
```

### Add a multi-port application with a port range and named ports

```bash
port-manager add Linedance/20_APPS_Web \
  --range 68000-68999 \
  --ports "Backend=68100,Frontend=68000,Ollama=68434" \
  --purpose "Linedance Web Application" \
  --path /Projects/Linedance/20_APPS_Web
```

You can also pass per-port purposes using `Name=Port:Purpose` or repeat `--ports` / `-m`:

```bash
port-manager add -g Linedance -n 20_APPS_Web \
  -r 68000-68999 \
  -m Backend=68100:REST-API \
  -m Frontend=68000:Web-UI \
  -m Ollama=68434:Local-LLM \
  -P "Linedance Web Application" \
  -a /Projects/Linedance/20_APPS_Web
```

### List ports

```bash
# Tabular overview
port-manager list

# Filter by group, name, port, path, or free-text search
port-manager list --group Linedance
port-manager list --port 68100
port-manager list --search ollama

# Expand multi-port apps into one row per port, sorted by port number
port-manager list --flat --sort port

# Output as YAML or JSON
port-manager list -o yaml
port-manager list -o json
```

### Show one entry (`get`)

```bash
port-manager get Linedance/20_APPS_Web
port-manager get --port 68100
```

### Update ports or applications

```bash
# Update a single-port entry
port-manager update infra/postgres --port 5433 --purpose "Postgres 17"

# Add or modify named ports on a multi-port application
port-manager update Linedance/20_APPS_Web --ports "Redis=68200:Cache,Backend=68105"

# Remove a named port from a multi-port application
port-manager update Linedance/20_APPS_Web --remove-port Ollama

# Resize a port range
port-manager update Linedance/20_APPS_Web --range 68000-69999

# Look up entry by an existing port number
port-manager update --by-port 5433 --path /opt/homebrew/var/postgresql
```

### Delete ports or applications

```bash
# Delete a single named port from a multi-port application
port-manager delete Linedance/20_APPS_Web --port-name Ollama

# Delete an entire application or single-port entry
port-manager delete Linedance/20_APPS_Web
port-manager delete --group infra --name postgres
port-manager delete --port 5433
```

### Check port availability & inspect configuration

```bash
# Check if a port or range is free in ports.yaml
port-manager check 68100
port-manager check 68000-68999

# Also check if a local process is listening on 127.0.0.1:<port>
port-manager check 5432 --live

# Display resolved installation and ports.yaml paths
port-manager info

# Scan current folder (or a project path) for apps & port definitions
port-manager scan
port-manager scan /Projects/Linedance/20_APPS_Web --register --group Linedance --range 68000-68999
```

## Example `ports.yaml`

```yaml
version: 1
entries:
  - group: infra
    name: postgres
    purpose: Local PostgreSQL database
    port: 5432
    app_path: /usr/local/var/postgres
  - group: Linedance
    name: 20_APPS_Web
    purpose: Linedance Web Application
    port_range: 68000-68999
    ports:
      - name: Frontend
        port: 68000
      - name: Backend
        port: 68100
      - name: Ollama
        port: 68434
    app_path: /Projects/Linedance/20_APPS_Web
```

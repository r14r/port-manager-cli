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

## Examples

### Two Groups (`Demos1` & `Demos2`) with 3 Multi-Port Websites

Add two groups containing 3 websites in total (also available via `just demos-add` and rendered with `just demo demos`):

```bash
# Group Demos1 — Website & Manager
port-manager add -g Demos1 -n Website -r 28000-28099 -m Backend=28010:API -m Frontend=28000:UI -m Ollama=28034:LLM
port-manager add -g Demos1 -n Manager -r 28100-28199 -m Backend=28110:API -m Frontend=28100:UI

# Group Demos2 — Website
port-manager add -g Demos2 -n Website -r 28300-28399 -m Backend=28310:API -m Frontend=28300:UI -m Ollama=28334:LLM

# View grouped & flat tables
port-manager list
port-manager list --flat --sort port
port-manager list --group Demos1
```

![port-manager multi-group examples demo](docs/assets/images/demo-demos.gif)
![port-manager multi-group examples screenshot](docs/assets/images/screenshot-demos.png)

## Usage

### Add a single-port service

```bash
port-manager add \
  --group Demos \
  --name Basic \
  --port 8080 \
  --purpose "Basic Web Service" \
  --path ./Demos/Basic
```

### Add a multi-port application with a port range and named ports

```bash
port-manager add Demos/Advanced \
  --range 68000-68999 \
  --ports "Backend=68100,Frontend=68000,Ollama=68434" \
  --purpose "Full-Stack AI App" \
  --path ./Demos/Advanced
```

You can also pass per-port purposes using `Name=Port:Purpose` or repeat `--ports` / `-m`:

```bash
port-manager add -g Demos -n Advanced \
  -r 68000-68999 \
  -m Backend=68100:REST-API \
  -m Frontend=68000:Web-UI \
  -m Ollama=68434:Local-LLM \
  -P "Full-Stack AI App" \
  -a ./Demos/Advanced
```

### List ports

```bash
# Tabular overview
port-manager list

# Filter by group, name, port, path, or free-text search
port-manager list --group Demos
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
port-manager get Demos/Advanced
port-manager get --port 68100
```

### Update ports or applications

```bash
# Update a single-port entry
port-manager update Demos/Basic --port 8081 --purpose "Updated Web Service"

# Add or modify named ports on a multi-port application
port-manager update Demos/Advanced --ports "Redis=68200:Cache,Backend=68105"

# Remove a named port from a multi-port application
port-manager update Demos/Advanced --remove-port Ollama

# Resize a port range
port-manager update Demos/Advanced --range 68000-69999

# Look up entry by an existing port number
port-manager update --by-port 8081 --path ./Demos/Basic
```

### Delete ports or applications

```bash
# Delete a single named port from a multi-port application
port-manager delete Demos/Advanced --port-name Ollama

# Delete an entire application or single-port entry
port-manager delete Demos/Advanced
port-manager delete --group Demos --name Basic
port-manager delete --port 8081
```

### Check port availability & inspect configuration

```bash
# Check if a port or range is free in ports.yaml
port-manager check 68100
port-manager check 68000-68999

# Also check if a local process is listening on 127.0.0.1:<port>
port-manager check 8080 --live

# Display resolved installation and ports.yaml paths
port-manager info

# Scan current folder (or a project path) for apps & port definitions
port-manager scan
port-manager scan ./Demos/Advanced --register --group Demos --range 68000-68999
```

## Example `ports.yaml`

```yaml
version: 1
entries:
  - group: Demos
    name: Basic
    purpose: Basic Web Service
    port: 8080
    app_path: ./Demos/Basic
  - group: Demos
    name: Advanced
    purpose: Full-Stack AI App
    port_range: 68000-68999
    ports:
      - name: Frontend
        port: 68000
      - name: Backend
        port: 68100
      - name: Ollama
        port: 68434
    app_path: ./Demos/Advanced
```

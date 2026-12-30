---
title: CLI Commands
permalink: /commands/
---

All commands support the global `--config` / `-c` flag to target a specific `ports.yaml` file.

## `list`

**Aliases**: `ls`

Lists registered single-port services and multi-port applications.

```bash
port-manager list [flags]
```

### Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--group` | `-g` | | Filter by group (case-insensitive exact match). |
| `--name` | `-n` | | Filter by name or `group/name` substring. |
| `--port` | `-p` | `0` | Filter to entries owning or reserving this port. |
| `--path` | `-a` | | Filter by `app_path` substring. |
| `--search` | `-s` | | Search across group, name, purpose, path, and named ports. |
| `--flat` | | `false` | Expand multi-port applications into one row per named port. |
| `--sort` | | `group` | Sort order: `group`, `name`, or `port`. |
| `--output` | `-o` | `table` | Output format: `table`, `yaml`, or `json`. |

### Examples

```bash
port-manager list
port-manager list --group Demos
port-manager list --flat --sort port
port-manager list -o json
```

## `add`

Adds a new single-port definition or multi-port application to `ports.yaml`.

```bash
port-manager add [group/name] [flags]
```

The identifier can be supplied via `--group` and `--name`, or as a positional `group/name` shorthand (for example `Demos/Advanced`).

### Flags

| Flag | Short | Description |
| --- | --- | --- |
| `--group` | `-g` | Group name (defaults to `default` unless `group/name` is used). |
| `--name` | `-n` | Application or service name (supports `group/name`). |
| `--purpose` | `-P` | Purpose or description. |
| `--port` | `-p` | Single port number. |
| `--path` | `-a` | Application path (alias `--app-path`). |
| `--range` | `-r` | Port range for multi-port app (e.g. `68000-68999`). |
| `--ports` | `-m` | Named ports (`Name=Port` or `Name=Port:Purpose`), comma-separated or repeatable. |
| `--output` | `-o` | Output format: `table`, `yaml`, or `json`. |

### Examples

```bash
# Single-port entry
port-manager add -g Demos -n Basic -p 8080 -P "Basic Web Service" -a ./Demos/Basic

# Multi-port application
port-manager add Demos/Advanced \
  -r 68000-68999 \
  --ports "Backend=68100,Frontend=68000,Ollama=68434" \
  -P "Full-Stack AI App" \
  -a ./Demos/Advanced
```

## `update`

**Aliases**: `edit`, `set`

Modifies an existing single-port entry or multi-port application.

```bash
port-manager update [group/name] [flags]
```

### Target flags

| Flag | Short | Description |
| --- | --- | --- |
| `--group` | `-g` | Target entry group. |
| `--name` | `-n` | Target entry name (or `group/name`). |
| `--by-port` | | Locate the target entry by one of its current ports. |

### Modification flags

| Flag | Short | Description |
| --- | --- | --- |
| `--new-group` | | Move entry to a new group. |
| `--new-name` | | Rename the entry. |
| `--purpose` | `-P` | Update purpose description. |
| `--path` | `-a` | Update application path (alias `--app-path`). |
| `--port` | `-p` | Set single port number (converts entry to single-port). |
| `--range` | `-r` | Set or resize the port range (e.g. `68000-69999`). |
| `--clear-range` | | Remove the reserved port range. |
| `--ports` | `-m` | Add or update named ports (`Name=Port[:Purpose]`). |
| `--remove-port` | | Remove named port(s) by name (comma-separated or repeatable). |
| `--replace-ports` | | Replace the entire named ports list with `--ports`. |
| `--output` | `-o` | Output format: `table`, `yaml`, or `json`. |

### Examples

```bash
# Update single-port service
port-manager update Demos/Basic --port 8081 --purpose "Updated Web Service"

# Add/update and remove named ports on a multi-port app
port-manager update Demos/Advanced \
  --ports "Redis=68200:Cache,Backend=68105" \
  --remove-port Ollama

# Update by looking up an existing port
port-manager update --by-port 8081 --path ./Demos/Basic
```

## `delete`

**Aliases**: `rm`, `remove`

Deletes an entire entry or a single named port from a multi-port application.

```bash
port-manager delete [group/name] [flags]
```

### Flags

| Flag | Short | Description |
| --- | --- | --- |
| `--group` | `-g` | Entry group. |
| `--name` | `-n` | Entry name (or `group/name`). |
| `--port` | `-p` | Locate entry by port number. |
| `--port-name` | | Delete only the specified named port from a multi-port application. |

### Examples

```bash
port-manager delete Demos/Advanced --port-name Ollama
port-manager delete Demos/Advanced
port-manager delete --port 8081
```

## `get`

**Aliases**: `show`

Displays detailed information for a single entry, retrieves a specific named port number directly, or exports all ports as `.env` `KEY=VALUE` lines.

```bash
port-manager get [group/name] [port-name] [flags]
```

### Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--group` | `-g` | | Entry group. |
| `--name` | `-n` | | Entry name (or `group/name`). |
| `--port` | `-p` | `0` | Locate entry by port number. |
| `--port-name` | `-m` | | Retrieve a specific named port from a multi-port application. |
| `--raw` | `-q` | `false` | Print only the numeric port value (for single-port or named-port lookups). |
| `--output` | `-o` | `table` | Output format: `table`, `yaml`, `json`, or `env`. |

### Examples

```bash
# Full entry details
port-manager get Demos/Advanced
port-manager get --port 68100
port-manager get Demos/Advanced -o yaml

# Retrieve just the port number for a named port (ideal for scripts & .env)
port-manager get Demos/Advanced Backend
port-manager get -g Demos -n Advanced --port-name Frontend

# Retrieve the numeric port for a single-port service
port-manager get Demos/Basic --raw

# Export all ports as KEY=VALUE environment variables
port-manager get Demos/Advanced -o env
```

## `check`

Checks whether a port number or port range is available in the registry. Exits with a non-zero status if the port or range is already allocated.

```bash
port-manager check 68100
port-manager check 68000-68999
port-manager check 5432 --live
```

Passing `--live` also performs a quick TCP probe against `127.0.0.1:<port>` to see if a local process is currently listening.

## `scan`

Scans the current directory (or `[dir]`) for applications and files containing port definitions, and cross-references every discovered port against `ports.yaml`.

![port-manager scan demo]({{ '/assets/images/demo-scan.gif' | relative_url }})

![port-manager scan screenshot]({{ '/assets/images/screenshot-scan.png' | relative_url }})

```bash
port-manager scan [dir] [flags]
```

### Supported files & frameworks

- **Environment files**: `.env`, `.env.*` (`*PORT*` variables, `APP_URL`, `OLLAMA_HOST`, `DATABASE_URL`, etc.)
- **Docker**: `Dockerfile`, `Dockerfile.*`, `*.Dockerfile`, `docker-compose.yml/yaml`, `compose.yml/yaml`
- **Frontend / Node.js**: `package.json`, `vite.config.*`, `vue.config.*`, `nuxt.config.*`, `next.config.*`, `angular.json`, `astro.config.*`, `svelte.config.*`, `webpack.config.*`
- **Laravel / PHP**: `composer.json`, `artisan`, `config/*.php`, `.env`
- **FastAPI / Python**: `pyproject.toml`, `requirements.txt`, `*.py` (`uvicorn.run`, Flask `app.run`, Django, Streamlit)
- **Other apps**: Go (`ListenAndServe`), Spring Boot (`application.properties`/`.yml`), Nginx (`nginx.conf`), Caddy (`Caddyfile`), `Makefile`, `justfile`, `Procfile`, and `config.{yaml,yml,json,toml}`

### Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--depth` | `-d` | `5` | Maximum directory recursion depth (`0` for unlimited). |
| `--unregistered` | | `false` | Show only discovered ports not yet registered in `ports.yaml`. |
| `--register` | | `false` | Register discovered ports into `ports.yaml`. |
| `--group` | `-g` | | Group name when using `--register`. |
| `--name` | `-n` | | Application name when using `--register` (defaults to folder name). |
| `--purpose` | `-P` | | Purpose description when using `--register`. |
| `--range` | `-r` | | Optional reserved port range when using `--register` (e.g. `68000-68999`). |
| `--output` | `-o` | `table` | Output format: `table`, `yaml`, or `json`. |

### Examples

```bash
# Scan the current folder
port-manager scan

# Scan another directory and show only unregistered ports
port-manager scan ./Demos/Advanced --unregistered

# Scan and register discovered ports directly into ports.yaml
port-manager scan ./Demos/Advanced \
  --register \
  --group Demos \
  --range 68000-68999
```

## `info`

**Aliases**: `config`

Displays the CLI version, executable path, resolved `ports.yaml` path, file existence status, and entry/port counts.

```bash
port-manager info
```

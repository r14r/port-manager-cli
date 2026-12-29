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
port-manager list --group Linedance
port-manager list --flat --sort port
port-manager list -o json
```

## `add`

Adds a new single-port definition or multi-port application to `ports.yaml`.

```bash
port-manager add [group/name] [flags]
```

The identifier can be supplied via `--group` and `--name`, or as a positional `group/name` shorthand (for example `Linedance/20_APPS_Web`).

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
port-manager add -g infra -n postgres -p 5432 -P "Local Postgres" -a /usr/local/var/postgres

# Multi-port application
port-manager add Linedance/20_APPS_Web \
  -r 68000-68999 \
  --ports "Backend=68100,Frontend=68000,Ollama=68434" \
  -P "Linedance Web App" \
  -a /Projects/Linedance/20_APPS_Web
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
port-manager update infra/postgres --port 5433 --purpose "Postgres 17"

# Add/update and remove named ports on a multi-port app
port-manager update Linedance/20_APPS_Web \
  --ports "Redis=68200:Cache,Backend=68105" \
  --remove-port Ollama

# Update by looking up an existing port
port-manager update --by-port 5433 --path /opt/homebrew/var/postgresql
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
port-manager delete Linedance/20_APPS_Web --port-name Ollama
port-manager delete Linedance/20_APPS_Web
port-manager delete --port 5433
```

## `get`

**Aliases**: `show`

Displays detailed information for a single entry.

```bash
port-manager get Linedance/20_APPS_Web
port-manager get --port 68100
port-manager get Linedance/20_APPS_Web -o yaml
```

## `check`

Checks whether a port number or port range is available in the registry. Exits with a non-zero status if the port or range is already allocated.

```bash
port-manager check 68100
port-manager check 68000-68999
port-manager check 5432 --live
```

Passing `--live` also performs a quick TCP probe against `127.0.0.1:<port>` to see if a local process is currently listening.

## `info`

**Aliases**: `config`

Displays the CLI version, executable path, resolved `ports.yaml` path, file existence status, and entry/port counts.

```bash
port-manager info
```

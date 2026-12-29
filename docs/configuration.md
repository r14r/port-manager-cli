---
title: Configuration
permalink: /configuration/
---

`port-manager` stores all port definitions in a single human-readable YAML file (`ports.yaml`).

## Registry path resolution

The path to `ports.yaml` is resolved in the following priority order:

1. **CLI flag**: `--config <path>` / `-c <path>`
2. **Environment variable**: `PORT_MANAGER_CONFIG`
3. **Relative to installation folder** (default):
   - If the executable resides in a `bin/` directory (`<prefix>/bin/port-manager`), the registry path is `<prefix>/etc/port-manager/ports.yaml`.
   - Otherwise (`<dir>/port-manager`), the registry path is `<dir>/etc/port-manager/ports.yaml`.

### Examples

| Executable Path | Resolved Registry Path |
| --- | --- |
| `/usr/local/bin/port-manager` | `/usr/local/etc/port-manager/ports.yaml` |
| `/opt/homebrew/bin/port-manager` | `/opt/homebrew/etc/port-manager/ports.yaml` |
| `/Users/alice/.local/bin/port-manager` | `/Users/alice/.local/etc/port-manager/ports.yaml` |
| `/opt/port-manager/port-manager` | `/opt/port-manager/etc/port-manager/ports.yaml` |

### Overriding the registry path

Use `--config` / `-c` for one-off commands:

```bash
port-manager -c ./local-ports.yaml list
```

Or export `PORT_MANAGER_CONFIG` in your shell:

```bash
export PORT_MANAGER_CONFIG="$HOME/.config/port-manager/ports.yaml"
port-manager list
```

## `ports.yaml` schema

The registry file uses schema version `1` and contains an `entries` list supporting both single-port services and multi-port applications:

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
        purpose: Web UI
      - name: Backend
        port: 68100
        purpose: REST API
      - name: Ollama
        port: 68434
        purpose: Local LLM
    app_path: /Projects/Linedance/20_APPS_Web
```

### Entry fields

| Field | Type | Description |
| --- | --- | --- |
| `group` | `string` | Logical group or project namespace (defaults to `default`). |
| `name` | `string` | Unique service or application name within its `group`. |
| `purpose` | `string` | Optional human-readable description of the service or app. |
| `port` | `int` | Single port number (for single-port entries only). |
| `port_range` | `string` | Optional inclusive reserved range `start-end` (for multi-port apps). |
| `ports` | `list` | List of named ports (`name`, `port`, optional `purpose`) for multi-port apps. |
| `app_path` | `string` | Optional filesystem path to the application directory or binary. |

## Validation and conflict rules

Every write operation (`add` and `update`) enforces strict consistency before saving atomically:

- **Unique identity**: `(group, name)` must be unique (case-insensitive).
- **Single vs. multi-port separation**: An entry must specify either a single `port`, or a `port_range` / `ports` list—not both simultaneously.
- **No duplicate ports**: No two entries (or two named ports within the same application) may claim the same port number.
- **No overlapping ranges**: Reserved `port_range` blocks cannot overlap each other or contain a port already assigned to another entry.
- **In-range named ports**: When an application defines a `port_range`, every named port on that application must fall within `[start, end]`.
- **Standard TCP/UDP range warnings**: Positive port numbers above `65535` (such as custom logical ranges like `68000-68999`) are allowed, with a non-fatal warning printed to `stderr`.

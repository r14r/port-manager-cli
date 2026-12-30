---
title: Examples
permalink: /examples/
---

This walkthrough demonstrates managing **two groups (`Demos1` and `Demos2`) with 3 multi-port websites in total**, each with its own reserved port range and named service ports.

![port-manager multi-group examples demo]({{ '/assets/images/demo-demos.gif' | relative_url }})

## Port allocation plan

| Group | App | Reserved Range | Named Ports |
| --- | --- | --- | --- |
| `Demos1` | `Website` | `28000-28099` | `Frontend=28000` (UI), `Backend=28010` (API), `Ollama=28034` (LLM) |
| `Demos1` | `Manager` | `28100-28199` | `Frontend=28100` (UI), `Backend=28110` (API) |
| `Demos2` | `Website` | `28300-28399` | `Frontend=28300` (UI), `Backend=28310` (API), `Ollama=28334` (LLM) |

Notice that `Demos1` and `Demos2` can both contain an application named `Website` without colliding because entries are uniquely identified by `(group, name)` and each app reserves a non-overlapping port block.

## Step 1: Add the two groups and 3 websites

Run the commands below (also printed by `just demos-add`):

```bash
# Group Demos1 — Website (Frontend, Backend, Ollama)
port-manager add -g Demos1 -n Website -r 28000-28099 \
  -m Backend=28010:API \
  -m Frontend=28000:UI \
  -m Ollama=28034:LLM

# Group Demos1 — Manager (Frontend, Backend)
port-manager add -g Demos1 -n Manager -r 28100-28199 \
  -m Backend=28110:API \
  -m Frontend=28100:UI

# Group Demos2 — Website (Frontend, Backend, Ollama)
port-manager add -g Demos2 -n Website -r 28300-28399 \
  -m Backend=28310:API \
  -m Frontend=28300:UI \
  -m Ollama=28334:LLM
```

## Step 2: List all registered websites

### Grouped overview

```bash
port-manager list
```

```text
GROUP   NAME     PORT / RANGE  NAMED PORTS                                  PURPOSE  APP PATH
Demos1  Manager  28100-28199   Frontend=28100, Backend=28110                -        -
Demos1  Website  28000-28099   Frontend=28000, Backend=28010, Ollama=28034  -        -
Demos2  Website  28300-28399   Frontend=28300, Backend=28310, Ollama=28334  -        -
```

### Expanded flat view (sorted by port)

```bash
port-manager list --flat --sort port
```

```text
GROUP   NAME     PORT NAME  PORT   RANGE        PURPOSE  APP PATH
Demos1  Website  Frontend   28000  28000-28099  UI       -
Demos1  Website  Backend    28010  28000-28099  API      -
Demos1  Website  Ollama     28034  28000-28099  LLM      -
Demos1  Manager  Frontend   28100  28100-28199  UI       -
Demos1  Manager  Backend    28110  28100-28199  API      -
Demos2  Website  Frontend   28300  28300-28399  UI       -
Demos2  Website  Backend    28310  28300-28399  API      -
Demos2  Website  Ollama     28334  28300-28399  LLM      -
```

![port-manager examples list screenshot]({{ '/assets/images/screenshot-demos.png' | relative_url }})

## Step 3: Filter by group or inspect one app

```bash
# Show only websites in Demos1
port-manager list --group Demos1

# Show only websites in Demos2
port-manager list --group Demos2

# Show full details for Demos1/Website
port-manager get Demos1/Website
```

## Step 4: Retrieve a port for a specific app & port name

You can query a single numeric port directly by specifying the app (`group/name` or `-g`/`-n`) and the named port (as a second positional argument or via `--port-name` / `-m`):

```bash
# Positional shorthand: prints just the port number
port-manager get Demos1/Website Backend
# 28010

port-manager get Demos1/Website Frontend
# 28000

port-manager get Demos1/Website Ollama
# 28034

# Explicit flags (case-insensitive port name lookup)
port-manager get -g Demos2 -n Website --port-name Backend
# 28310

# Single-port service: pass --raw (-q) to print only the number
port-manager get Demos/Basic --raw
# 8080
```

### Use in shell scripts or export as `.env` variables

```bash
# Capture a single port into a shell variable
BACKEND_PORT=$(port-manager get Demos1/Website Backend)
echo "API running on http://localhost:${BACKEND_PORT}"

# Export all named ports of an app as KEY=VALUE lines
port-manager get Demos1/Website -o env
```

```text
FRONTEND_PORT=28000
BACKEND_PORT=28010
OLLAMA_PORT=28034
```

You can also format a single named port as `json`, `yaml`, or `env`:

```bash
port-manager get Demos1/Website Backend -o env
# BACKEND_PORT=28010

port-manager get Demos1/Website Backend -o json
# {
#   "name": "Backend",
#   "port": 28010,
#   "purpose": "API"
# }
```

## Step 5: Check port and range availability

```bash
# Already allocated named port -> reports Demos1/Website ("Backend")
port-manager check 28010

# Unassigned port inside Demos2/Website's reserved range -> reports range conflict
port-manager check 28350

# Free range between Demos1/Manager and Demos2/Website -> available
port-manager check 28200-28299
```

## Resulting `ports.yaml`

```yaml
version: 1
entries:
  - group: Demos1
    name: Manager
    port_range: 28100-28199
    ports:
      - name: Frontend
        port: 28100
        purpose: UI
      - name: Backend
        port: 28110
        purpose: API
  - group: Demos1
    name: Website
    port_range: 28000-28099
    ports:
      - name: Frontend
        port: 28000
        purpose: UI
      - name: Backend
        port: 28010
        purpose: API
      - name: Ollama
        port: 28034
        purpose: LLM
  - group: Demos2
    name: Website
    port_range: 28300-28399
    ports:
      - name: Frontend
        port: 28300
        purpose: UI
      - name: Backend
        port: 28310
        purpose: API
      - name: Ollama
        port: 28334
        purpose: LLM
```

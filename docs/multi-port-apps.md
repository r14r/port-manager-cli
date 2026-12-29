---
title: Multi-Port Applications
permalink: /multi-port-apps/
---

Modern local applications often require multiple ports at once—such as a frontend dev server, a backend API, a cache, and a local LLM runtime. `port-manager` models multi-port applications as first-class entries with an optional reserved **Port Range** and **Named Ports**.

![port-manager multi-port demo]({{ '/assets/images/demo-multi-port.gif' | relative_url }})

## Example: `Linedance/20_APPS_Web`

Suppose your application `Linedance/20_APPS_Web` reserves ports `68000-68999` and allocates:

- **Frontend** = `68000`
- **Backend** = `68100`
- **Ollama** = `68434`

### Registering the application

You can register the application and all of its named ports in a single command:

```bash
port-manager add Linedance/20_APPS_Web \
  --range 68000-68999 \
  --ports "Backend = 68100, Frontend=68000, Ollama=68434" \
  --purpose "Linedance Web App" \
  --path /Projects/Linedance/20_APPS_Web
```

You can also attach individual descriptions to each named port using `Name=Port:Purpose`:

```bash
port-manager add Linedance/20_APPS_Web \
  --range 68000-68999 \
  --ports "Frontend=68000:Web UI" \
  --ports "Backend=68100:REST API" \
  --ports "Ollama=68434:Local LLM" \
  --purpose "Linedance Web App" \
  --path /Projects/Linedance/20_APPS_Web
```

## Viewing multi-port apps

### Grouped table view

```bash
port-manager list
```

```text
GROUP      NAME         PORT / RANGE  NAMED PORTS                                  PURPOSE            APP PATH
Linedance  20_APPS_Web  68000-68999   Frontend=68000, Backend=68100, Ollama=68434  Linedance Web App  /Projects/Linedance/20_APPS_Web
```

### Flat view (one row per port)

Use `--flat` to expand every named port into its own row—especially helpful with `--sort port`:

```bash
port-manager list --flat --sort port
```

```text
GROUP      NAME         PORT NAME  PORT   RANGE        PURPOSE            APP PATH
Linedance  20_APPS_Web  Frontend   68000  68000-68999  Linedance Web App  /Projects/Linedance/20_APPS_Web
Linedance  20_APPS_Web  Backend    68100  68000-68999  Linedance Web App  /Projects/Linedance/20_APPS_Web
Linedance  20_APPS_Web  Ollama     68434  68000-68999  Linedance Web App  /Projects/Linedance/20_APPS_Web
```

![port-manager multi-port screenshot]({{ '/assets/images/screenshot-multi-port.png' | relative_url }})

### Detailed inspection

```bash
port-manager get Linedance/20_APPS_Web
```

```text
App:         Linedance/20_APPS_Web
Group:       Linedance
Name:        20_APPS_Web
Purpose:     Linedance Web App
App Path:    /Projects/Linedance/20_APPS_Web
Port Range:  68000-68999
Named Ports:
  Frontend  = 68000
  Backend   = 68100
  Ollama    = 68434
```

## Managing named ports over time

### Adding or updating named ports

`update --ports` merges into the existing named ports list (updating ports with matching names and adding new ones):

```bash
port-manager update Linedance/20_APPS_Web --ports "Redis=68200:Cache,Backend=68105"
```

### Removing a named port

Remove a single named port with either `update --remove-port` or `delete --port-name`:

```bash
port-manager update Linedance/20_APPS_Web --remove-port Ollama
# or
port-manager delete Linedance/20_APPS_Web --port-name Ollama
```

### Reserving a range first

You can reserve a port range before assigning any named ports:

```bash
port-manager add Linedance/30_APPS_Mobile \
  --range 69000-69999 \
  --purpose "Reserved for upcoming mobile services" \
  --path /Projects/Linedance/30_APPS_Mobile
```

Later, attach named ports as services are introduced:

```bash
port-manager update Linedance/30_APPS_Mobile --ports "API=69100,Metro=69081"
```

## Range protection

Whenever a `port_range` is configured:

- Every named port belonging to that application is validated to stay within `[start, end]`.
- No other entry can claim a single port or an overlapping range inside `[start, end]`.
- `port-manager check 68500` reports that port `68500` falls inside the reserved range `68000-68999` of `Linedance/20_APPS_Web`.

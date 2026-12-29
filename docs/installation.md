---
title: Installation
permalink: /installation/
---

`port-manager` compiles to a single static Go binary with no runtime dependencies.

## Prerequisites

- **Go 1.24+** (to build from source)
- **just** or **Make** (optional, for the provided `justfile` / `Makefile` build, install, VHS demo, and Jekyll docs tasks)

## Global installation (`/usr/local`)

By default, `just install` (or `make install`) installs the binary and initializes the global registry under `/usr/local`:

- **Binary**: `/usr/local/bin/port-manager`
- **Registry**: `/usr/local/etc/port-manager/ports.yaml`

```bash
git clone https://github.com/r14r/port-manager-cli.git
cd port-manager-cli
sudo just install
# or: sudo make install
```

If `/usr/local/etc/port-manager/ports.yaml` already exists, `make install` preserves your existing registry untouched.

### Permissions for non-root edits

If you want to run `port-manager add/update/delete` without `sudo`, grant your user write permissions on the config directory and registry file:

```bash
sudo chown -R "$(whoami)" /usr/local/etc/port-manager
```

## Custom installation prefix

Because `port-manager` resolves `ports.yaml` relative to its own binary location, you can install it under any prefix (such as `$HOME/.local` or `/opt/homebrew`):

```bash
make install PREFIX="$HOME/.local"
```

This installs:

- **Binary**: `$HOME/.local/bin/port-manager`
- **Registry**: `$HOME/.local/etc/port-manager/ports.yaml`

Make sure `$HOME/.local/bin` is in your `PATH`.

## Building without Make

You can build directly with `go build`:

```bash
go build -ldflags "-s -w -X main.version=$(cat VERSION)" -o bin/port-manager ./cmd/port-manager
```

When run from `./bin/port-manager`, it automatically resolves its registry relative to the parent directory at `./etc/port-manager/ports.yaml`.

## Verifying the installation

Run `port-manager info` to confirm the binary version and resolved registry location:

```bash
port-manager info
```

Example output:

```text
Version:          0.0.1
Executable:       /usr/local/bin/port-manager
Ports File:       /usr/local/etc/port-manager/ports.yaml
File Exists:      true
Entries:          0 (0 multi-port apps)
Assigned Ports:   0
```

## Running the test suite

```bash
go test -v -race ./...
go vet ./...
```

## Uninstalling

```bash
sudo make uninstall
```

`make uninstall` removes `/usr/local/bin/port-manager` while keeping `/usr/local/etc/port-manager/ports.yaml` intact so your port definitions are not accidentally lost.

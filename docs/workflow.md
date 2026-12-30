---
title: Workflow
permalink: /workflow/
---

This end-to-end workflow covers every step of using `port-manager` in day-to-day development: from discovering existing ports and registering an app, to retrieving its assigned ports and wiring them into **Docker Compose**, **Laravel**, and **`.env`** files.

## 1. Discover existing ports & pick a free range

Before assigning ports to a new or existing repository, scan the project folder for already hardcoded ports and check that your target port range is free in `ports.yaml`:

```bash
# Scan the current project for .env, Dockerfile, compose.yaml, Vue, Laravel, FastAPI, etc.
port-manager scan

# Check that your planned range is not already reserved by another app
port-manager check 28000-28099
```

## 2. Register the application in `ports.yaml`

Register your app with a group, name, reserved port range, named ports, and application path:

```bash
port-manager add -g Demos1 -n Website \
  -r 28000-28099 \
  -m Frontend=28000:UI \
  -m Backend=28010:API \
  -m Ollama=28034:LLM \
  -P "Customer Portal" \
  -a "$PWD"
```

Alternatively, if your project already has `.env` or `compose.yaml` files with ports, register everything directly from the scan:

```bash
port-manager scan . --register --group Demos1 --name Website --range 28000-28099
```

Verify the registration:

```bash
port-manager get Demos1/Website
```

## 3. Retrieve ports for scripts and tooling

Once registered, `ports.yaml` becomes your single source of truth. Retrieve either a single port number or all ports of an app as `KEY=VALUE` environment variables:

```bash
# Single named port (prints only the port number)
port-manager get Demos1/Website Frontend   # -> 28000
port-manager get Demos1/Website Backend    # -> 28010
port-manager get Demos1/Website Ollama     # -> 28034

# Explicit flag syntax
port-manager get -g Demos1 -n Website --port-name Backend

# Single-port service
port-manager get Demos/Basic --raw         # -> 8080

# All ports of an app formatted as dotenv variables
port-manager get Demos1/Website -o env
# FRONTEND_PORT=28000
# BACKEND_PORT=28010
# OLLAMA_PORT=28034
```

## 4. Use ports in Docker & Docker Compose

### Option A: Pass ports dynamically to `docker compose`

Reference environment variables with defaults in your `compose.yaml`:

```yaml
services:
  frontend:
    build: ./web
    ports:
      - "${FRONTEND_PORT:-28000}:5173"

  backend:
    build: ./api
    ports:
      - "${BACKEND_PORT:-28010}:8000"

  ollama:
    image: ollama/ollama
    ports:
      - "${OLLAMA_PORT:-28034}:11434"
```

Then start the stack using the ports stored in `port-manager`:

```bash
# Generate an env file for Docker Compose
port-manager get Demos1/Website -o env > .env.ports
docker compose --env-file .env.ports up -d
```

Or export them directly into the current shell session without creating an extra file:

```bash
eval "$(port-manager get Demos1/Website -o env | sed 's/^/export /')"
docker compose up -d
```

### Option B: Pass a single port to `docker run`

```bash
docker run -d --name website-api \
  -p "$(port-manager get Demos1/Website Backend):8000" \
  my-website-api:latest
```

## 5. Use ports in Laravel & `.env`

### Laravel `.env` configuration

In a Laravel project (with or without Laravel Sail / Vite), keep port keys driven by `port-manager`:

```dotenv
APP_NAME="Website"
APP_PORT=28010
APP_URL=http://localhost:${APP_PORT}
VITE_PORT=28000
FORWARD_DB_PORT=28054
```

### Sync `.env` values from `port-manager`

You can generate a `.env.ports` file or sync your Laravel `.env` using a small shell snippet (ideal inside a project `justfile` or `Makefile`):

```bash
APP_PORT=$(port-manager get Demos1/Website Backend)
VITE_PORT=$(port-manager get Demos1/Website Frontend)

# Start Laravel directly on its registered port
php artisan serve --host=127.0.0.1 --port="$APP_PORT"

# Or start Laravel Sail with registered ports
APP_PORT="$APP_PORT" VITE_PORT="$VITE_PORT" ./vendor/bin/sail up -d
```

To write or refresh port entries inside an existing `.env` file automatically:

```bash
set_env_port() {
  local file="$1" key="$2" val="$3"
  if grep -q "^${key}=" "$file" 2>/dev/null; then
    sed -i.bak "s|^${key}=.*|${key}=${val}|" "$file" && rm -f "${file}.bak"
  else
    printf "%s=%s\n" "$key" "$val" >> "$file"
  fi
}

set_env_port .env APP_PORT  "$(port-manager get Demos1/Website Backend)"
set_env_port .env VITE_PORT "$(port-manager get Demos1/Website Frontend)"
```

### Frontend & API dev servers (Vue / Vite, FastAPI)

The same retrieval pattern works directly for local dev servers:

```bash
# Vite / Vue
npx vite --port "$(port-manager get Demos1/Website Frontend)"

# FastAPI / Uvicorn
uvicorn main:app --reload --port "$(port-manager get Demos1/Website Backend)"
```

### Automating with a project `justfile`

Putting `port-manager get` in your project's `justfile` keeps every team member on the exact same ports:

```just
app := "Demos1/Website"

ports-sync:
    port-manager get {{app}} -o env > .env.ports

up: ports-sync
    docker compose --env-file .env.ports up -d

serve-laravel:
    php artisan serve --port="$(port-manager get {{app}} Backend)"

serve-web:
    cd web && npm run dev -- --port "$(port-manager get {{app}} Frontend)"
```

## 6. Maintain & verify running services

As your application grows, keep the registry in sync and verify live listeners:

```bash
# Add a Redis port to the existing app inside its reserved range
port-manager update Demos1/Website --ports "Redis=28063:Cache"

# Verify whether a process is actively listening on the registered port
port-manager check "$(port-manager get Demos1/Website Backend)" --live

# Re-scan your repo to ensure no new unregistered ports crept into .env or compose.yaml
port-manager scan --unregistered

# Remove a retired named port or delete the whole app when decommissioned
port-manager delete Demos1/Website --port-name Redis
```

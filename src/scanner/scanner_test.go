package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func TestScanMultiFrameworkWorkspace(t *testing.T) {
	root := t.TempDir()

	// 1. Root .env + compose.yaml
	writeTestFile(t, root, ".env", `
# App ports
FRONTEND_PORT=68000
BACKEND_PORT=68100
OLLAMA_HOST=http://127.0.0.1:68434
`)
	writeTestFile(t, root, "compose.yaml", `
services:
  frontend:
    image: node:22
    ports:
      - "127.0.0.1:68000:5173/tcp"
  backend:
    build: ./api
    ports:
      - "${API_PORT:-68100}:8000"
  ollama:
    image: ollama/ollama
    ports:
      - target: 11434
        published: 68434
`)

	// 2. Vue / Vite frontend app
	writeTestFile(t, root, "web/package.json", `{
  "name": "web-app",
  "dependencies": { "vue": "^3.5.0" },
  "devDependencies": { "vite": "^6.0.0" },
  "scripts": {
    "dev": "vite --port 5173",
    "preview": "vite preview --port 4173"
  }
}`)
	writeTestFile(t, root, "web/vite.config.ts", `
export default {
  server: {
    port: 5174
  }
}
`)

	// 3. FastAPI backend + Dockerfile
	writeTestFile(t, root, "api/pyproject.toml", `
[project]
dependencies = ["fastapi", "uvicorn"]
`)
	writeTestFile(t, root, "api/main.py", `
from fastapi import FastAPI
import uvicorn

app = FastAPI()

if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8000)
`)
	writeTestFile(t, root, "api/Dockerfile", `
FROM python:3.12-slim
ENV APP_PORT=8001
EXPOSE 8000/tcp
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
`)

	// 4. Laravel app
	writeTestFile(t, root, "laravel/artisan", "#!/usr/bin/env php\n")
	writeTestFile(t, root, "laravel/composer.json", `{
  "require": { "laravel/framework": "^11.0" },
  "scripts": {
    "serve": "php artisan serve --port=8088"
  }
}`)
	writeTestFile(t, root, "laravel/.env", `
APP_URL=http://localhost:8088
FORWARD_DB_PORT=3307
`)
	writeTestFile(t, root, "laravel/config/database.php", `<?php
return ['port' => env('DB_PORT', 3306)];
`)

	// 5. Other apps: Go + Spring Boot + Nginx
	writeTestFile(t, root, "svc-go/go.mod", "module example.com/svc\n")
	writeTestFile(t, root, "svc-go/main.go", `package main
import "net/http"
func main() { http.ListenAndServe(":9090", nil) }
`)
	writeTestFile(t, root, "svc-spring/application.properties", "server.port=8085\n")
	writeTestFile(t, root, "proxy/nginx.conf", "server {\n  listen 8443 ssl;\n}\n")

	// 6. Ignored directory must NOT be scanned
	writeTestFile(t, root, "web/node_modules/fake/.env", "PORT=9999\n")

	res, err := Scan(root, Options{MaxDepth: 5})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	foundPorts := make(map[int]bool)
	for _, f := range res.Findings {
		foundPorts[f.Port] = true
	}

	expectedPorts := []int{68000, 68100, 68434, 5173, 4173, 5174, 8000, 8001, 8088, 3307, 3306, 9090, 8085, 8443}
	for _, p := range expectedPorts {
		if !foundPorts[p] {
			t.Errorf("expected port %d to be discovered; findings=%+v", p, res.Findings)
		}
	}
	if foundPorts[9999] {
		t.Error("expected node_modules port 9999 to be skipped")
	}

	// Verify frameworks detected
	frameworks := make(map[string]bool)
	for _, a := range res.Apps {
		for _, fw := range a.Frameworks {
			frameworks[fw] = true
		}
	}
	for _, wantFW := range []string{"Docker Compose", "Docker", "Vue", "Vite", "FastAPI", "Laravel", "Go", "Spring Boot", "Nginx"} {
		if !frameworks[wantFW] {
			t.Errorf("expected framework %q to be detected; apps=%+v", wantFW, res.Apps)
		}
	}
}

package scanner

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Options configures how Scan traverses and analyzes a directory tree.
type Options struct {
	MaxDepth int // 0 means unlimited
}

// DetectedApp represents an application/framework detected in a directory.
type DetectedApp struct {
	Path       string   `json:"path" yaml:"path"`
	Name       string   `json:"name" yaml:"name"`
	Frameworks []string `json:"frameworks" yaml:"frameworks"`
}

// Finding represents a single discovered port reference in a file.
type Finding struct {
	AppDir     string `json:"app_dir" yaml:"app_dir"`
	Source     string `json:"source" yaml:"source"`         // e.g. ".env", "Docker Compose", "Dockerfile", "Vue/Vite", "Laravel", "FastAPI"
	Name       string `json:"name" yaml:"name"`             // inferred service / port name
	Port       int    `json:"port" yaml:"port"`             // port number
	File       string `json:"file" yaml:"file"`             // relative file path
	Line       int    `json:"line,omitempty" yaml:"line,omitempty"`
	Detail     string `json:"detail,omitempty" yaml:"detail,omitempty"`
	Status     string `json:"status,omitempty" yaml:"status,omitempty"`           // populated by CLI cross-reference ("free", "registered", "range")
	Registered string `json:"registered_by,omitempty" yaml:"registered_by,omitempty"`
}

// Result holds all detected apps and discovered ports from a scan.
type Result struct {
	RootDir  string        `json:"root_dir" yaml:"root_dir"`
	Apps     []DetectedApp `json:"apps" yaml:"apps"`
	Findings []Finding     `json:"findings" yaml:"findings"`
}

var skippedDirs = map[string]bool{
	".git":          true,
	".hg":           true,
	".svn":          true,
	"node_modules":  true,
	"vendor":        true,
	".venv":         true,
	"venv":          true,
	"__pycache__":   true,
	".mypy_cache":   true,
	".pytest_cache": true,
	"dist":          true,
	"build":         true,
	"_site":         true,
	".next":         true,
	".nuxt":         true,
	".svelte-kit":   true,
	".astro":        true,
	".cache":        true,
	".bundle":       true,
	".jekyll-cache": true,
	".sass-cache":   true,
	"target":        true,
	".idea":         true,
	".vscode":       true,
	".antigravity":  true,
	"coverage":      true,
}

const maxFileSizeBytes = 1 << 20 // 1 MiB

// Regular expressions used across file parsers.
var (
	reEnvLine       = regexp.MustCompile(`^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+?)\s*$`)
	reVarDefault    = regexp.MustCompile(`\$\{[A-Za-z0-9_]+:-(\d+)\}`)
	reURLPort       = regexp.MustCompile(`(?i)(?:https?|ws|wss|postgres(?:ql)?|mysql|mariadb|redis|rediss|mongodb|amqp|tcp|http\+unix)://[^/\s"'` + "`" + `]+:(\d{2,5})(?:[/\s"'` + "`" + `]|$)`)
	reHostPort      = regexp.MustCompile(`(?i)\b(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::\]):(\d{2,5})\b`)
	reFlagPort      = regexp.MustCompile(`(?:--port(?:=|\s+)|--server\.port(?:=|\s+)|(?:-p\s+))(\d{2,5})\b`)
	reBindPort      = regexp.MustCompile(`(?:--bind|-b)(?:=|\s+)["']?(?:[0-9a-zA-Z.*_-]*):(\d{2,5})["']?`)
	reEnvAssignPort = regexp.MustCompile(`\b([A-Za-z_]*PORT)\s*=\s*["']?(\d{2,5})["']?`)
	reRunserverPort = regexp.MustCompile(`runserver\s+(?:[0-9a-zA-Z.*_-]*:)?(\d{2,5})\b`)

	reJSConfigPort   = regexp.MustCompile(`(?i)\bport\s*:\s*(?:Number\([^)]*\)\s*\|\|\s*|parseInt\([^)]*\)\s*\|\|\s*|process\.env\.[A-Za-z0-9_]+\s*\|\|\s*)?(\d{2,5})\b`)
	reJSJSONPort     = regexp.MustCompile(`(?i)"port"\s*:\s*(\d{2,5})\b`)
	rePyCallPort     = regexp.MustCompile(`(?i)\bport\s*=\s*(?:int\(\s*os\.(?:getenv|environ\.get)\([^,]+,\s*["']?(\d{2,5})["']?\)\s*\)|(\d{2,5}))`)
	rePyConstPort    = regexp.MustCompile(`^\s*([A-Z_]*PORT)\s*(?::\s*int)?\s*=\s*(?:int\(\s*os\.(?:getenv|environ\.get)\([^,]+,\s*["']?(\d{2,5})["']?\)\s*\)|(\d{2,5}))`)
	rePHPEnvPort     = regexp.MustCompile(`env\(\s*['"]([A-Za-z0-9_]*PORT)['"]\s*,\s*['"]?(\d{2,5})['"]?\s*\)`)
	reSpringPropPort = regexp.MustCompile(`^\s*([A-Za-z0-9_.-]*port)\s*[:=]\s*(\d{2,5})\b`)
	reNginxListen    = regexp.MustCompile(`(?i)^\s*listen\s+(?:\[::\]:|(?:\d{1,3}\.){3}\d{1,3}:)?(\d{1,5})\b`)
	reCaddySite      = regexp.MustCompile(`^\s*(?:https?://)?(?:localhost|127\.0\.0\.1|0\.0\.0\.0)?:(\d{2,5})\s*\{`)
	reGoListen       = regexp.MustCompile(`(?:ListenAndServe|ListenAndServeTLS|net\.Listen)\([^)]*":(\d{2,5})"`)
	reDockerExpose   = regexp.MustCompile(`(?i)^\s*EXPOSE\s+(.+)$`)
	reDockerEnv      = regexp.MustCompile(`(?i)^\s*(?:ENV|ARG)\s+(.+)$`)
	reGenericYAML    = regexp.MustCompile(`(?i)^\s*([A-Za-z0-9_-]*port)\s*:\s*["']?(\d{2,5})["']?\s*(?:#.*)?$`)
	reGenericTOML    = regexp.MustCompile(`(?i)^\s*([A-Za-z0-9_-]*port)\s*=\s*["']?(\d{2,5})["']?\s*(?:#.*)?$`)
)

// Scan inspects rootDir recursively for applications and files declaring ports.
func Scan(rootDir string, opts Options) (*Result, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve directory %q: %w", rootDir, err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("cannot access %q: %w", absRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", absRoot)
	}

	dirFrameworks := make(map[string]map[string]bool)
	var findings []Finding
	seen := make(map[string]bool)

	addFramework := func(dir, fw string) {
		if fw == "" {
			return
		}
		if dirFrameworks[dir] == nil {
			dirFrameworks[dir] = make(map[string]bool)
		}
		dirFrameworks[dir][fw] = true
	}

	addFinding := func(f Finding) {
		if f.Port <= 0 {
			return
		}
		key := fmt.Sprintf("%s:%d:%d", f.File, f.Line, f.Port)
		if seen[key] {
			return
		}
		seen[key] = true
		findings = append(findings, f)
	}

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil // skip unreadable entries gracefully
		}

		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return nil
		}

		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if skippedDirs[d.Name()] {
				return filepath.SkipDir
			}
			if opts.MaxDepth > 0 {
				depth := strings.Count(filepath.ToSlash(rel), "/") + 1
				if depth > opts.MaxDepth {
					return filepath.SkipDir
				}
			}
			return nil
		}

		if opts.MaxDepth > 0 && rel != "." {
			depth := strings.Count(filepath.ToSlash(rel), "/")
			if depth > opts.MaxDepth {
				return nil
			}
		}

		fi, err := d.Info()
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxFileSizeBytes {
			return nil
		}

		dir := filepath.Dir(rel)
		base := d.Name()
		lower := strings.ToLower(base)

		switch {
		case isEnvFile(lower):
			scanEnvFile(path, rel, dir, addFinding)

		case isComposeFile(lower):
			addFramework(dir, "Docker Compose")
			scanComposeFile(path, rel, dir, addFinding)

		case isDockerfile(base, lower):
			addFramework(dir, "Docker")
			scanDockerfile(path, rel, dir, addFinding)

		case lower == "package.json":
			fws := scanPackageJSON(path, rel, dir, addFinding)
			for _, fw := range fws {
				addFramework(dir, fw)
			}

		case isFrontendConfig(lower):
			source := frontendConfigSource(lower)
			addFramework(dir, source)
			scanJSConfigFile(path, rel, dir, source, addFinding)

		case lower == "composer.json":
			if scanComposerJSON(path, rel, dir, addFinding) {
				addFramework(dir, "Laravel")
			} else {
				addFramework(dir, "PHP")
			}

		case lower == "artisan":
			addFramework(dir, "Laravel")

		case strings.HasSuffix(lower, ".php") && strings.Contains(filepath.ToSlash(rel), "config/"):
			scanPHPConfigFile(path, rel, dir, addFinding)

		case lower == "pyproject.toml" || lower == "requirements.txt":
			for _, fw := range detectPythonFrameworks(path) {
				addFramework(dir, fw)
			}

		case strings.HasSuffix(lower, ".py"):
			if fw := scanPythonFile(path, rel, dir, addFinding); fw != "" {
				addFramework(dir, fw)
			}

		case lower == "go.mod":
			addFramework(dir, "Go")

		case strings.HasSuffix(lower, ".go") && !strings.HasSuffix(lower, "_test.go"):
			scanGoFile(path, rel, dir, addFinding)

		case isSpringConfig(lower):
			addFramework(dir, "Spring Boot")
			scanSpringConfig(path, rel, dir, addFinding)

		case lower == "nginx.conf" || (strings.HasSuffix(lower, ".conf") && strings.Contains(strings.ToLower(filepath.ToSlash(rel)), "nginx")):
			addFramework(dir, "Nginx")
			scanNginxFile(path, rel, dir, addFinding)

		case lower == "caddyfile":
			addFramework(dir, "Caddy")
			scanCaddyfile(path, rel, dir, addFinding)

		case isTaskOrScriptFile(lower):
			scanTaskFile(path, rel, dir, addFinding)

		case isGenericConfigFile(lower):
			scanGenericConfigFile(path, rel, dir, addFinding)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Build sorted DetectedApp list
	var apps []DetectedApp
	for dir, fwSet := range dirFrameworks {
		var fws []string
		for fw := range fwSet {
			fws = append(fws, fw)
		}
		sort.Strings(fws)
		name := filepath.Base(absRoot)
		if dir != "." {
			name = filepath.ToSlash(dir)
		}
		apps = append(apps, DetectedApp{
			Path:       filepath.ToSlash(dir),
			Name:       name,
			Frameworks: fws,
		})
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Path < apps[j].Path })

	// Enrich findings with detected framework context when source is generic ".env"
	for i := range findings {
		if findings[i].Source == ".env" {
			if fws := dirFrameworks[findings[i].AppDir]; len(fws) > 0 {
				if fws["Laravel"] {
					findings[i].Source = "Laravel (.env)"
				} else if fws["FastAPI"] {
					findings[i].Source = "FastAPI (.env)"
				} else if fws["Vue"] || fws["Vite"] || fws["Nuxt"] {
					findings[i].Source = "Vue/Vite (.env)"
				}
			}
		}
		findings[i].AppDir = filepath.ToSlash(findings[i].AppDir)
		findings[i].File = filepath.ToSlash(findings[i].File)
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].AppDir != findings[j].AppDir {
			return findings[i].AppDir < findings[j].AppDir
		}
		if findings[i].Port != findings[j].Port {
			return findings[i].Port < findings[j].Port
		}
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		return findings[i].Line < findings[j].Line
	})

	return &Result{
		RootDir:  absRoot,
		Apps:     apps,
		Findings: findings,
	}, nil
}

func isEnvFile(lower string) bool {
	return lower == ".env" || strings.HasPrefix(lower, ".env.")
}

func isComposeFile(lower string) bool {
	if lower == "compose.yml" || lower == "compose.yaml" || lower == "docker-compose.yml" || lower == "docker-compose.yaml" {
		return true
	}
	if (strings.HasPrefix(lower, "docker-compose.") || strings.HasPrefix(lower, "compose.")) &&
		(strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")) {
		return true
	}
	return false
}

func isDockerfile(base, lower string) bool {
	return lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile") || base == "Containerfile"
}

func isFrontendConfig(lower string) bool {
	prefixes := []string{"vite.config.", "vue.config.", "nuxt.config.", "next.config.", "astro.config.", "svelte.config.", "webpack.config."}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return lower == "angular.json"
}

func frontendConfigSource(lower string) string {
	switch {
	case strings.HasPrefix(lower, "vite.config."):
		return "Vite"
	case strings.HasPrefix(lower, "vue.config."):
		return "Vue"
	case strings.HasPrefix(lower, "nuxt.config."):
		return "Nuxt"
	case strings.HasPrefix(lower, "next.config."):
		return "Next.js"
	case lower == "angular.json":
		return "Angular"
	case strings.HasPrefix(lower, "astro.config."):
		return "Astro"
	case strings.HasPrefix(lower, "svelte.config."):
		return "Svelte"
	default:
		return "Webpack"
	}
}

func isSpringConfig(lower string) bool {
	if lower == "application.properties" || lower == "application.yml" || lower == "application.yaml" {
		return true
	}
	if strings.HasPrefix(lower, "application-") &&
		(strings.HasSuffix(lower, ".properties") || strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")) {
		return true
	}
	return false
}

func isTaskOrScriptFile(lower string) bool {
	return lower == "makefile" || lower == "justfile" || lower == "procfile" || lower == "taskfile.yml" || lower == "taskfile.yaml" || strings.HasSuffix(lower, ".sh")
}

func isGenericConfigFile(lower string) bool {
	switch lower {
	case "config.yaml", "config.yml", "config.json", "config.toml", "appsettings.json":
		return true
	}
	return strings.HasPrefix(lower, "appsettings.") && strings.HasSuffix(lower, ".json")
}

func scanEnvFile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		m := reEnvLine.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		key := m[1]
		val := stripInlineComment(m[2])
		val = strings.Trim(val, `"'`)
		upperKey := strings.ToUpper(key)

		if strings.Contains(upperKey, "PORT") {
			if p, ok := extractEnvPortValue(val); ok {
				emit(Finding{
					AppDir: dir,
					Source: ".env",
					Name:   inferNameFromEnvKey(key),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: fmt.Sprintf("%s=%s", key, val),
				})
				continue
			}
		}

		// URL or host:port values (e.g. APP_URL=http://localhost:8000, OLLAMA_HOST=0.0.0.0:11434)
		if um := reURLPort.FindStringSubmatch(val); um != nil {
			if p, ok := parsePortCandidate(um[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: ".env",
					Name:   inferNameFromEnvKey(key),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: fmt.Sprintf("%s=%s", key, val),
				})
				continue
			}
		}
		if hm := reHostPort.FindStringSubmatch(val); hm != nil {
			if p, ok := parsePortCandidate(hm[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: ".env",
					Name:   inferNameFromEnvKey(key),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: fmt.Sprintf("%s=%s", key, val),
				})
			}
		}
	}
}

func scanComposeFile(path, rel, dir string, emit func(Finding)) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return
	}
	doc := root.Content[0]
	servicesNode := findYAMLMapValue(doc, "services")
	if servicesNode == nil || servicesNode.Kind != yaml.MappingNode {
		return
	}

	for i := 0; i+1 < len(servicesNode.Content); i += 2 {
		svcName := servicesNode.Content[i].Value
		svcNode := servicesNode.Content[i+1]
		if svcNode.Kind != yaml.MappingNode {
			continue
		}

		if portsNode := findYAMLMapValue(svcNode, "ports"); portsNode != nil && portsNode.Kind == yaml.SequenceNode {
			for _, item := range portsNode.Content {
				switch item.Kind {
				case yaml.ScalarNode:
					if p, ok := parseComposeShortPort(item.Value); ok {
						emit(Finding{
							AppDir: dir,
							Source: "Docker Compose",
							Name:   svcName,
							Port:   p,
							File:   rel,
							Line:   item.Line,
							Detail: fmt.Sprintf("service %s ports: %s", svcName, item.Value),
						})
					}
				case yaml.MappingNode:
					pub := findYAMLMapValue(item, "published")
					tgt := findYAMLMapValue(item, "target")
					chosen := pub
					if chosen == nil {
						chosen = tgt
					}
					if chosen != nil {
						if p, ok := extractEnvPortValue(chosen.Value); ok {
							emit(Finding{
								AppDir: dir,
								Source: "Docker Compose",
								Name:   svcName,
								Port:   p,
								File:   rel,
								Line:   chosen.Line,
								Detail: fmt.Sprintf("service %s published=%s", svcName, chosen.Value),
							})
						}
					}
				}
			}
		}

		if exposeNode := findYAMLMapValue(svcNode, "expose"); exposeNode != nil && exposeNode.Kind == yaml.SequenceNode {
			for _, item := range exposeNode.Content {
				if p, ok := parseComposeShortPort(item.Value); ok {
					emit(Finding{
						AppDir: dir,
						Source: "Docker Compose",
						Name:   svcName,
						Port:   p,
						File:   rel,
						Line:   item.Line,
						Detail: fmt.Sprintf("service %s expose: %s", svcName, item.Value),
					})
				}
			}
		}

		if envNode := findYAMLMapValue(svcNode, "environment"); envNode != nil {
			scanComposeEnvNode(envNode, svcName, rel, dir, emit)
		}
	}
}

func scanComposeEnvNode(node *yaml.Node, svcName, rel, dir string, emit func(Finding)) {
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			k := node.Content[i].Value
			v := node.Content[i+1].Value
			if strings.Contains(strings.ToUpper(k), "PORT") {
				if p, ok := extractEnvPortValue(v); ok {
					emit(Finding{
						AppDir: dir,
						Source: "Docker Compose",
						Name:   svcName,
						Port:   p,
						File:   rel,
						Line:   node.Content[i+1].Line,
						Detail: fmt.Sprintf("service %s env %s=%s", svcName, k, v),
					})
				}
			}
		}
	case yaml.SequenceNode:
		for _, item := range node.Content {
			k, v, found := strings.Cut(item.Value, "=")
			if !found {
				continue
			}
			if strings.Contains(strings.ToUpper(k), "PORT") {
				if p, ok := extractEnvPortValue(v); ok {
					emit(Finding{
						AppDir: dir,
						Source: "Docker Compose",
						Name:   svcName,
						Port:   p,
						File:   rel,
						Line:   item.Line,
						Detail: fmt.Sprintf("service %s env %s", svcName, item.Value),
					})
				}
			}
		}
	}
}

// parseComposeShortPort extracts the published/host port from Docker Compose port syntax:
// "8080:80", "127.0.0.1:68100:8000/tcp", "${APP_PORT:-8080}:80", "68434"
func parseComposeShortPort(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	s = strings.Trim(s, `"'`)
	if idx := strings.Index(s, "/"); idx > 0 {
		s = s[:idx]
	}
	// Replace ${VAR:-DEFAULT} with DEFAULT before splitting on ":"
	s = reVarDefault.ReplaceAllString(s, "$1")

	parts := strings.Split(s, ":")
	switch len(parts) {
	case 1:
		return parsePortCandidate(parts[0])
	case 2:
		// HOST:CONTAINER -> prefer HOST port; if empty (":80"), fall back to CONTAINER
		if p, ok := parsePortCandidate(parts[0]); ok {
			return p, true
		}
		return parsePortCandidate(parts[1])
	default:
		// IP:HOST:CONTAINER (including IPv6 brackets) -> second-to-last is HOST port
		if p, ok := parsePortCandidate(parts[len(parts)-2]); ok {
			return p, true
		}
		return parsePortCandidate(parts[len(parts)-1])
	}
}

func scanDockerfile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if m := reDockerExpose.FindStringSubmatch(trimmed); m != nil {
			for _, tok := range strings.Fields(m[1]) {
				tok = strings.SplitN(tok, "/", 2)[0]
				if p, ok := parsePortCandidate(tok); ok {
					emit(Finding{
						AppDir: dir,
						Source: "Dockerfile",
						Name:   "expose",
						Port:   p,
						File:   rel,
						Line:   idx + 1,
						Detail: trimmed,
					})
				}
			}
			continue
		}
		if m := reDockerEnv.FindStringSubmatch(trimmed); m != nil {
			rest := m[1]
			if k, v, ok := strings.Cut(rest, "="); ok {
				if strings.Contains(strings.ToUpper(strings.TrimSpace(k)), "PORT") {
					if p, ok := extractEnvPortValue(strings.Trim(strings.Fields(v)[0], `"'`)); ok {
						emit(Finding{
							AppDir: dir,
							Source: "Dockerfile",
							Name:   inferNameFromEnvKey(strings.TrimSpace(k)),
							Port:   p,
							File:   rel,
							Line:   idx + 1,
							Detail: trimmed,
						})
					}
				}
			} else if fields := strings.Fields(rest); len(fields) >= 2 && strings.Contains(strings.ToUpper(fields[0]), "PORT") {
				if p, ok := extractEnvPortValue(strings.Trim(fields[1], `"'`)); ok {
					emit(Finding{
						AppDir: dir,
						Source: "Dockerfile",
						Name:   inferNameFromEnvKey(fields[0]),
						Port:   p,
						File:   rel,
						Line:   idx + 1,
						Detail: trimmed,
					})
				}
			}
			continue
		}
		for _, m := range reFlagPort.FindAllStringSubmatch(trimmed, -1) {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: "Dockerfile",
					Name:   "cmd",
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanPackageJSON(path, rel, dir string, emit func(Finding)) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var pkg struct {
		Name            string            `json:"name"`
		Scripts         map[string]string `json:"scripts"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}

	hasDep := func(names ...string) bool {
		for _, n := range names {
			if _, ok := pkg.Dependencies[n]; ok {
				return true
			}
			if _, ok := pkg.DevDependencies[n]; ok {
				return true
			}
		}
		return false
	}

	var fws []string
	if hasDep("vue", "@vue/cli-service") {
		fws = append(fws, "Vue")
	}
	if hasDep("nuxt", "nuxt3") {
		fws = append(fws, "Nuxt")
	}
	if hasDep("vite") {
		fws = append(fws, "Vite")
	}
	if hasDep("next") {
		fws = append(fws, "Next.js")
	}
	if hasDep("react") {
		fws = append(fws, "React")
	}
	if hasDep("@angular/core") {
		fws = append(fws, "Angular")
	}
	if hasDep("svelte", "@sveltejs/kit") {
		fws = append(fws, "Svelte")
	}
	if hasDep("astro") {
		fws = append(fws, "Astro")
	}
	if hasDep("@nestjs/core") {
		fws = append(fws, "NestJS")
	}
	if hasDep("express", "fastify", "koa", "hono") {
		fws = append(fws, "Node.js")
	}
	if len(fws) == 0 {
		fws = append(fws, "Node.js")
	}

	source := strings.Join(fws, "/")
	lines, _ := readLines(path)

	for scriptName, cmdStr := range pkg.Scripts {
		lineNum := findLineContaining(lines, fmt.Sprintf(`"%s"`, scriptName))
		for _, m := range reFlagPort.FindAllStringSubmatch(cmdStr, -1) {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   scriptName,
					Port:   p,
					File:   rel,
					Line:   lineNum,
					Detail: fmt.Sprintf("script %s: %s", scriptName, cmdStr),
				})
			}
		}
		for _, m := range reEnvAssignPort.FindAllStringSubmatch(cmdStr, -1) {
			if p, ok := parsePortCandidate(m[2]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   scriptName,
					Port:   p,
					File:   rel,
					Line:   lineNum,
					Detail: fmt.Sprintf("script %s: %s", scriptName, cmdStr),
				})
			}
		}
	}

	return fws
}

func scanJSConfigFile(path, rel, dir, source string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
			continue
		}
		if m := reJSConfigPort.FindStringSubmatch(trimmed); m != nil {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   strings.ToLower(source),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		} else if m := reJSJSONPort.FindStringSubmatch(trimmed); m != nil {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   strings.ToLower(source),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanComposerJSON(path, rel, dir string, emit func(Finding)) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var comp struct {
		Require map[string]string `json:"require"`
		Scripts map[string]any    `json:"scripts"`
	}
	if err := json.Unmarshal(data, &comp); err != nil {
		return false
	}
	_, isLaravel := comp.Require["laravel/framework"]
	source := "PHP"
	if isLaravel {
		source = "Laravel"
	}

	lines, _ := readLines(path)
	for name, raw := range comp.Scripts {
		var cmds []string
		switch v := raw.(type) {
		case string:
			cmds = []string{v}
		case []any:
			for _, item := range v {
				if s, ok := item.(string); ok {
					cmds = append(cmds, s)
				}
			}
		}
		lineNum := findLineContaining(lines, fmt.Sprintf(`"%s"`, name))
		for _, c := range cmds {
			for _, m := range reFlagPort.FindAllStringSubmatch(c, -1) {
				if p, ok := parsePortCandidate(m[1]); ok {
					emit(Finding{
						AppDir: dir,
						Source: source,
						Name:   name,
						Port:   p,
						File:   rel,
						Line:   lineNum,
						Detail: fmt.Sprintf("script %s: %s", name, c),
					})
				}
			}
			for _, m := range reHostPort.FindAllStringSubmatch(c, -1) {
				if p, ok := parsePortCandidate(m[1]); ok {
					emit(Finding{
						AppDir: dir,
						Source: source,
						Name:   name,
						Port:   p,
						File:   rel,
						Line:   lineNum,
						Detail: fmt.Sprintf("script %s: %s", name, c),
					})
				}
			}
		}
	}
	return isLaravel
}

func scanPHPConfigFile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "*") {
			continue
		}
		for _, m := range rePHPEnvPort.FindAllStringSubmatch(trimmed, -1) {
			if p, ok := parsePortCandidate(m[2]); ok {
				emit(Finding{
					AppDir: dir,
					Source: "Laravel",
					Name:   inferNameFromEnvKey(m[1]),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func detectPythonFrameworks(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lower := strings.ToLower(string(data))
	var fws []string
	checks := []struct {
		needle string
		label  string
	}{
		{"fastapi", "FastAPI"},
		{"uvicorn", "Uvicorn"},
		{"flask", "Flask"},
		{"django", "Django"},
		{"streamlit", "Streamlit"},
		{"gradio", "Gradio"},
	}
	for _, c := range checks {
		if strings.Contains(lower, c.needle) {
			fws = append(fws, c.label)
		}
	}
	return fws
}

func scanPythonFile(path, rel, dir string, emit func(Finding)) string {
	lines, err := readLines(path)
	if err != nil {
		return ""
	}
	source := "Python"
	detectedFW := ""
	for _, line := range lines {
		l := strings.ToLower(line)
		switch {
		case strings.Contains(l, "fastapi"):
			source = "FastAPI"
			detectedFW = "FastAPI"
		case strings.Contains(l, "uvicorn") && detectedFW == "":
			source = "FastAPI/Uvicorn"
			detectedFW = "Uvicorn"
		case strings.Contains(l, "flask") && detectedFW == "":
			source = "Flask"
			detectedFW = "Flask"
		case strings.Contains(l, "django") && detectedFW == "":
			source = "Django"
			detectedFW = "Django"
		}
	}

	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if m := rePyCallPort.FindStringSubmatch(trimmed); m != nil {
			raw := m[1]
			if raw == "" {
				raw = m[2]
			}
			if p, ok := parsePortCandidate(raw); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   strings.TrimSuffix(filepath.Base(rel), ".py"),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
				continue
			}
		}
		if m := rePyConstPort.FindStringSubmatch(trimmed); m != nil {
			raw := m[2]
			if raw == "" {
				raw = m[3]
			}
			if p, ok := parsePortCandidate(raw); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   inferNameFromEnvKey(m[1]),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
	return detectedFW
}

func scanGoFile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		if m := reGoListen.FindStringSubmatch(trimmed); m != nil {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: "Go",
					Name:   strings.TrimSuffix(filepath.Base(rel), ".go"),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanSpringConfig(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if m := reSpringPropPort.FindStringSubmatch(trimmed); m != nil {
			if p, ok := parsePortCandidate(m[2]); ok {
				emit(Finding{
					AppDir: dir,
					Source: "Spring Boot",
					Name:   m[1],
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanNginxFile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if m := reNginxListen.FindStringSubmatch(trimmed); m != nil {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: "Nginx",
					Name:   "listen",
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanCaddyfile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if m := reCaddySite.FindStringSubmatch(trimmed); m != nil {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: "Caddy",
					Name:   "caddy",
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanTaskFile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	source := filepath.Base(rel)
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, m := range reFlagPort.FindAllStringSubmatch(trimmed, -1) {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   inferCommandName(trimmed),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
		for _, m := range reBindPort.FindAllStringSubmatch(trimmed, -1) {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   inferCommandName(trimmed),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
		for _, m := range reRunserverPort.FindAllStringSubmatch(trimmed, -1) {
			if p, ok := parsePortCandidate(m[1]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   "django",
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
		for _, m := range reEnvAssignPort.FindAllStringSubmatch(trimmed, -1) {
			if p, ok := parsePortCandidate(m[2]); ok {
				emit(Finding{
					AppDir: dir,
					Source: source,
					Name:   inferNameFromEnvKey(m[1]),
					Port:   p,
					File:   rel,
					Line:   idx + 1,
					Detail: trimmed,
				})
			}
		}
	}
}

func scanGenericConfigFile(path, rel, dir string, emit func(Finding)) {
	lines, err := readLines(path)
	if err != nil {
		return
	}
	lower := strings.ToLower(rel)
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		switch {
		case strings.HasSuffix(lower, ".json"):
			if m := reJSJSONPort.FindStringSubmatch(trimmed); m != nil {
				if p, ok := parsePortCandidate(m[1]); ok {
					emit(Finding{AppDir: dir, Source: "Config", Name: "port", Port: p, File: rel, Line: idx + 1, Detail: trimmed})
				}
			}
			for _, m := range reURLPort.FindAllStringSubmatch(trimmed, -1) {
				if p, ok := parsePortCandidate(m[1]); ok {
					emit(Finding{AppDir: dir, Source: "Config", Name: "url", Port: p, File: rel, Line: idx + 1, Detail: trimmed})
				}
			}
		case strings.HasSuffix(lower, ".toml"):
			if m := reGenericTOML.FindStringSubmatch(trimmed); m != nil {
				if p, ok := parsePortCandidate(m[2]); ok {
					emit(Finding{AppDir: dir, Source: "Config", Name: m[1], Port: p, File: rel, Line: idx + 1, Detail: trimmed})
				}
			}
		default:
			if m := reGenericYAML.FindStringSubmatch(trimmed); m != nil {
				if p, ok := parsePortCandidate(m[2]); ok {
					emit(Finding{AppDir: dir, Source: "Config", Name: m[1], Port: p, File: rel, Line: idx + 1, Detail: trimmed})
				}
			}
		}
	}
}

func findYAMLMapValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func extractEnvPortValue(raw string) (int, bool) {
	raw = strings.TrimSpace(strings.Trim(raw, `"'`))
	if p, ok := parsePortCandidate(raw); ok {
		return p, true
	}
	if m := reVarDefault.FindStringSubmatch(raw); m != nil {
		return parsePortCandidate(m[1])
	}
	return 0, false
}

func parsePortCandidate(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 99999 {
		return 0, false
	}
	return n, true
}

func stripInlineComment(val string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(val); i++ {
		switch val[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || val[i-1] == ' ' || val[i-1] == '\t') {
				return strings.TrimSpace(val[:i])
			}
		}
	}
	return strings.TrimSpace(val)
}

func inferNameFromEnvKey(key string) string {
	k := strings.ToUpper(strings.TrimSpace(key))
	for _, prefix := range []string{"FORWARD_", "SAIL_", "VITE_", "NEXT_PUBLIC_", "NUXT_PUBLIC_"} {
		k = strings.TrimPrefix(k, prefix)
	}
	for _, suffix := range []string{"_PORT", "_URL", "_HOST", "_BASE_URL", "_ADDR"} {
		k = strings.TrimSuffix(k, suffix)
	}
	k = strings.Trim(k, "_")
	if k == "" || k == "PORT" {
		return "app"
	}
	return strings.ToLower(k)
}

func inferCommandName(line string) string {
	l := strings.ToLower(line)
	switch {
	case strings.Contains(l, "uvicorn"):
		return "uvicorn"
	case strings.Contains(l, "gunicorn"):
		return "gunicorn"
	case strings.Contains(l, "artisan"):
		return "laravel"
	case strings.Contains(l, "vite"):
		return "vite"
	case strings.Contains(l, "vue"):
		return "vue"
	case strings.Contains(l, "nuxt"):
		return "nuxt"
	case strings.Contains(l, "next"):
		return "next"
	case strings.Contains(l, "flask"):
		return "flask"
	case strings.Contains(l, "streamlit"):
		return "streamlit"
	case strings.Contains(l, "jekyll"):
		return "jekyll"
	default:
		return "cmd"
	}
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

func findLineContaining(lines []string, needle string) int {
	for i, l := range lines {
		if strings.Contains(l, needle) {
			return i + 1
		}
	}
	return 0
}

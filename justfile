set shell := ["bash", "-eu", "-o", "pipefail", "-c"]
set dotenv-load := false

app_name := "port-manager"
prefix   := "/usr/local"
version  := `cat VERSION 2>/dev/null || echo "0.0.1"`
ldflags  := "-s -w -X main.version=" + version
host     := "127.0.0.1"
port     := "4000"

# List available recipes
[private]
default:
    @just --list --unsorted

# ---------------------------------------------------------------------------
# Go CLI
# ---------------------------------------------------------------------------

# Build ./bin/port-manager with version from VERSION
[group('go')]
build:
    @mkdir -p bin
    go build -ldflags "{{ldflags}}" -o bin/{{app_name}} ./cmd/{{app_name}}

# Run Go unit and CLI integration tests with race detector
[group('go')]
test:
    go test -v -race ./...

# Run go vet static analysis
[group('go')]
vet:
    go vet ./...

# Build and run port-manager with optional arguments
[group('go')]
run *args: build
    ./bin/{{app_name}} {{args}}

# Install binary to <prefix>/bin/port-manager and initialize <prefix>/etc/port-manager/ports.yaml
[group('go')]
install target_prefix=prefix: build
    install -d "{{target_prefix}}/bin"
    install -m 0755 "bin/{{app_name}}" "{{target_prefix}}/bin/{{app_name}}"
    install -d "{{target_prefix}}/etc/{{app_name}}"
    @if [ ! -f "{{target_prefix}}/etc/{{app_name}}/ports.yaml" ]; then \
        printf "version: 1\nentries: []\n" > "{{target_prefix}}/etc/{{app_name}}/ports.yaml"; \
        chmod 0644 "{{target_prefix}}/etc/{{app_name}}/ports.yaml"; \
        echo "Initialized {{target_prefix}}/etc/{{app_name}}/ports.yaml"; \
    else \
        echo "Keeping existing {{target_prefix}}/etc/{{app_name}}/ports.yaml"; \
    fi
    @echo "Installed {{target_prefix}}/bin/{{app_name}}"
    @echo "Ports file: {{target_prefix}}/etc/{{app_name}}/ports.yaml"

# Remove installed binary (preserves ports.yaml)
[group('go')]
uninstall target_prefix=prefix:
    rm -f "{{target_prefix}}/bin/{{app_name}}"
    @echo "Removed {{target_prefix}}/bin/{{app_name}}"
    @echo "Note: {{target_prefix}}/etc/{{app_name}}/ports.yaml was preserved."

# ---------------------------------------------------------------------------
# VHS terminal animations & screenshots
# ---------------------------------------------------------------------------

# Render all VHS terminal GIF animations and PNG screenshots from demo/*.tape
[group('demos')]
demos: build
    @command -v vhs >/dev/null || { echo 'VHS required (https://github.com/charmbracelet/vhs)' >&2; exit 1; }
    @mkdir -p docs/assets/images
    @for tape in demo/*.tape; do \
        echo "Rendering $tape..."; \
        vhs "$tape"; \
    done

# Render a single VHS tape by name (e.g. just demo overview)
[group('demos')]
demo name: build
    @command -v vhs >/dev/null || { echo 'VHS required (https://github.com/charmbracelet/vhs)' >&2; exit 1; }
    @mkdir -p docs/assets/images
    vhs "demo/{{name}}.tape"

# ---------------------------------------------------------------------------
# Jekyll documentation site (docs/)
# ---------------------------------------------------------------------------

# Ensure Ruby, Bundler, and Jekyll gems are installed for docs/
[group('docs')]
docs-bootstrap:
    @command -v ruby >/dev/null || { echo 'Ruby required' >&2; exit 1; }
    @command -v bundle >/dev/null || { echo 'Bundler required: gem install bundler' >&2; exit 1; }
    @cd docs && (bundle check >/dev/null 2>&1 || bundle install)

# Validate YAML configuration, workflow, front matter, and SemVer VERSION
[group('docs')]
docs-fmt-check:
    @ruby -ryaml -e '%w[docs/_config.yml docs/_data/navigation.yml .github/workflows/pages.yml].each { |f| YAML.parse_file(f) }'
    @ruby -ryaml -e 'Dir["docs/*.md"].sort.each { |f| fm = File.read(f)[/\A---\n(.*?)\n---/m, 1] or abort("Missing front matter: #{f}"); YAML.safe_load(fm) }'
    @ruby -e 'abort "Invalid SemVer in VERSION" unless File.read("VERSION").strip.match?(/\A\d+\.\d+\.\d+\z/)'

# Run jekyll doctor against docs/
[group('docs')]
docs-lint: docs-bootstrap docs-fmt-check
    cd docs && bundle exec jekyll doctor

# Build static Jekyll site into docs/_site
[group('docs')]
docs-build: docs-lint
    cd docs && bundle exec jekyll build --strict_front_matter --destination _site
    @test -s docs/_site/index.html
    @test -s docs/_site/assets/css/main.css

# Serve Jekyll docs locally with live reload
[group('docs')]
docs-serve serve_host=host serve_port=port: docs-bootstrap
    cd docs && bundle exec jekyll serve --host {{serve_host}} --port {{serve_port}} --livereload --destination _site

# Clean Jekyll build cache and output
[group('docs')]
docs-clean:
    rm -rf docs/_site docs/.jekyll-cache docs/.sass-cache

# ---------------------------------------------------------------------------
# Combined / CI
# ---------------------------------------------------------------------------

# Run Go vet, tests, and docs YAML/front-matter validation
[group('ci')]
check: vet test docs-fmt-check

# Full build & verification pipeline
[group('ci')]
ci: check build

# Remove build and docs artifacts
[group('ci')]
clean: docs-clean
    rm -rf bin

[group('demo')]
demos-add:
    @echo "port-manager add -g Demos1 -n Website -r 28000-28099 -m Backend=28010:API -m Frontend=28000:UI -m Ollama=28034:LLM"
    @echo "port-manager add -g Demos1 -n Manager -r 28100-28199 -m Backend=28110:API -m Frontend=28100:UI"
    @echo "port-manager add -g Demos2 -n Website -r 28300-28399 -m Backend=28310:API -m Frontend=28300:UI -m Ollama=28334:LLM"

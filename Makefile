APP_NAME := port-manager
PREFIX   ?= /usr/local
BINDIR   := $(PREFIX)/bin
ETCDIR   := $(PREFIX)/etc/$(APP_NAME)
VERSION  := $(shell cat VERSION 2>/dev/null || echo "0.0.1")
LDFLAGS  := -s -w -X main.version=$(VERSION)

.PHONY: all build test vet install uninstall clean demos docs-build docs-serve

all: build

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP_NAME) ./cmd/$(APP_NAME)

test:
	go test -v -race ./...

vet:
	go vet ./...

install: build
	install -d "$(BINDIR)"
	install -m 0755 "bin/$(APP_NAME)" "$(BINDIR)/$(APP_NAME)"
	install -d "$(ETCDIR)"
	@if [ ! -f "$(ETCDIR)/ports.yaml" ]; then \
		printf "version: 1\nentries: []\n" > "$(ETCDIR)/ports.yaml"; \
		chmod 0644 "$(ETCDIR)/ports.yaml"; \
		echo "Initialized $(ETCDIR)/ports.yaml"; \
	else \
		echo "Keeping existing $(ETCDIR)/ports.yaml"; \
	fi
	@echo "Installed $(BINDIR)/$(APP_NAME)"
	@echo "Ports file: $(ETCDIR)/ports.yaml"

uninstall:
	rm -f "$(BINDIR)/$(APP_NAME)"
	@echo "Removed $(BINDIR)/$(APP_NAME)"
	@echo "Note: $(ETCDIR)/ports.yaml was preserved."

clean:
	rm -rf bin docs/_site docs/.jekyll-cache

demos: build
	@mkdir -p docs/assets/images
	@for tape in demo/*.tape; do echo "Rendering $$tape..."; vhs "$$tape"; done

docs-build:
	cd docs && bundle exec jekyll build --strict_front_matter --destination _site

docs-serve:
	cd docs && bundle exec jekyll serve --host 127.0.0.1 --port 4000 --livereload --destination _site

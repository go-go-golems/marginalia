.PHONY: all web dev test-web test-browser lint lintmax golangci-lint-install glazed-lint-build glazed-lint test build build-bin docker-lint gosec govulncheck logcopter-generate logcopter-check goreleaser release

all: lint test test-web build

BINARY ?= marginalia
MODULE ?= github.com/go-go-golems/marginalia
CMD_DIR ?= ./cmd/$(BINARY)

VERSION ?= v0.0.0
GORELEASER_ARGS ?= --skip=sign --snapshot --clean
GORELEASER_TARGET ?= --single-target
GOLANGCI_LINT_VERSION ?= $(shell cat .golangci-lint-version)
GOLANGCI_LINT_BIN ?= $(CURDIR)/.bin/golangci-lint
GLAZED_LINT_BIN ?= $(CURDIR)/.bin/glazed-lint
GLAZED_LINT_PKG ?= github.com/go-go-golems/glazed/cmd/tools/glazed-lint
GLAZED_LINT_TOOL_VERSION ?= $(shell GOWORK=off go list -m -f "{{.Version}}" github.com/go-go-golems/glazed)
GLAZED_LINT_FLAGS ?=
GO_PACKAGES ?= ./cmd/... ./internal/... ./pkg/...
# build-web is a tool for the build and no command of ours
GLAZED_LINT_DIRS ?= ./cmd/marginalia/... ./internal/... ./pkg/...

docker-lint:
	docker run --rm -v $(shell pwd):/app -w /app golangci/golangci-lint:$(GOLANGCI_LINT_VERSION) golangci-lint run -v $(GO_PACKAGES)

golangci-lint-install:
	@$(GOLANGCI_LINT_BIN) version 2>/dev/null | grep -qF "$(GOLANGCI_LINT_VERSION:v%=%)" || \
	GOBIN=$(dir $(GOLANGCI_LINT_BIN)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

glazed-lint-build:
	@echo "Building glazed-lint from pinned tool module..."
	@echo "Installing $(GLAZED_LINT_PKG)@$(GLAZED_LINT_TOOL_VERSION)"
	@GOBIN=$(dir $(GLAZED_LINT_BIN)) GOWORK=off go install $(GLAZED_LINT_PKG)@$(GLAZED_LINT_TOOL_VERSION)

glazed-lint: glazed-lint-build
	GOWORK=off go vet -vettool=$(GLAZED_LINT_BIN) $(GLAZED_LINT_FLAGS) $(GLAZED_LINT_DIRS)

lint: golangci-lint-install glazed-lint-build
	$(GOLANGCI_LINT_BIN) run -v $(GO_PACKAGES)
	GOWORK=off go vet -vettool=$(GLAZED_LINT_BIN) $(GLAZED_LINT_FLAGS) $(GLAZED_LINT_DIRS)

lintmax: golangci-lint-install glazed-lint-build
	$(GOLANGCI_LINT_BIN) run -v --max-same-issues=100 $(GO_PACKAGES)
	GOWORK=off go vet -vettool=$(GLAZED_LINT_BIN) $(GLAZED_LINT_FLAGS) $(GLAZED_LINT_DIRS)

gosec:
	GOWORK=off go install github.com/securego/gosec/v2/cmd/gosec@latest
	gosec -exclude-generated -exclude=G101,G304,G301,G306 -exclude-dir=.history ./...

govulncheck:
	GOWORK=off go install golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck ./...

test:
	GOWORK=off go test $(GO_PACKAGES)

# The page: built in a container, or with BUILD_WEB_LOCAL=1 by the pnpm of this computer
web:
	GOWORK=off go generate ./internal/web

build: web build-bin

# the program with the page inside
build-bin:
	mkdir -p ./dist
	GOWORK=off go build -tags embed -o ./dist/$(BINARY) $(CMD_DIR)

# The page while it is written: http://127.0.0.1:5174 asks the server on 8768
dev:
	pnpm -C web dev

test-web:
	pnpm -C web check
	pnpm -C web test

# In a browser without a window. Needs "make build", and once
# "pnpm -C web exec playwright install chromium-headless-shell"
test-browser:
	MARGINALIA=$(CURDIR)/dist/$(BINARY) pnpm -C web test:browser

logcopter-generate:
	GOWORK=off go generate .

logcopter-check:
	GOWORK=off go tool logcopter-gen -area-prefix go-go-golems.marginalia -strip-prefix $(MODULE) -check $(GO_PACKAGES)

goreleaser:
	GOWORK=off goreleaser release $(GORELEASER_ARGS) $(GORELEASER_TARGET)

tag-major:
	git tag $(shell svu major)

tag-minor:
	git tag $(shell svu minor)

tag-patch:
	git tag $(shell svu patch)

release:
	git push origin --tags
	GOWORK=off GOPROXY=proxy.golang.org go list -m $(MODULE)@$(shell svu current)

bump-go-go-golems:
	@deps="$$(awk '/^require[[:space:]]+github\.com\/go-go-golems\// { print $$2 } /^[[:space:]]*github\.com\/go-go-golems\// { print $$1 }' go.mod | sort -u)"; \
	if [ -z "$$deps" ]; then \
		echo "No github.com/go-go-golems dependencies in go.mod"; \
	else \
		echo "Bumping go-go-golems dependencies:"; \
		echo "$$deps"; \
		for dep in $$deps; do GOWORK=off go get "$${dep}@latest"; done; \
	fi
	GOWORK=off go mod tidy

install:
	GOWORK=off go install $(CMD_DIR)

# starter: Go API + Mantine UI in one binary, Postgres behind it.
#
# `make check` is the gate. It is what CI runs and what must be green before a
# push. CI calls these same targets rather than restating them, so the gate and
# the local run cannot drift apart.

SHELL := /bin/bash
.DEFAULT_GOAL := help

APP     := starter
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
IMAGE   ?= $(APP):$(VERSION)

# Not ./... : web/node_modules ships Go source of its own (flatted), and a JS
# dependency must not be able to break the Go build.
PKGS := ./cmd/... ./internal/...

WEB_DIR   := web
# Where Vite writes and //go:embed reads. Untracked apart from .keep.
WEBUI_DIR := internal/httpapi/webui
YARN      := corepack yarn

# go.mod's toolchain line is the Go pin. GOTOOLCHAIN=auto only ever moves up,
# so a newer Go on the PATH would otherwise build and lint with a different
# standard library than CI and the image, and the pinned golangci-lint cannot
# type-check a standard library newer than itself.
export GOTOOLCHAIN := $(shell sed -n 's/^toolchain //p' go.mod)

# Repo-scoped dev tools, installed with GOBIN so nothing lands in $GOPATH/bin
# and every checkout and CI run uses exactly these versions. Bump here.
TOOLS_DIR := $(CURDIR)/.tools
GOLANGCI_LINT_VERSION := v2.16.0
AIR_VERSION           := v1.67.6
GOVULNCHECK_VERSION   := v1.11.0
GOTESTSUM_VERSION     := v1.13.0
# Each tool lives in a directory named for its version, so bumping a pin is a
# new path and Make installs it; an old binary on disk can never satisfy a new
# pin.
GOLANGCI_LINT := $(TOOLS_DIR)/golangci-lint-$(GOLANGCI_LINT_VERSION)/golangci-lint
AIR           := $(TOOLS_DIR)/air-$(AIR_VERSION)/air
GOVULNCHECK   := $(TOOLS_DIR)/govulncheck-$(GOVULNCHECK_VERSION)/govulncheck
GOTESTSUM     := $(TOOLS_DIR)/gotestsum-$(GOTESTSUM_VERSION)/gotestsum

# The development database from compose.yaml, on a loopback port chosen to
# dodge a system Postgres. TEST_DATABASE_URL is the same server's admin
# database: each test creates and drops a scratch database of its own.
DB_PORT ?= 5440
export DATABASE_URL      ?= postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/$(APP)?sslmode=disable
export TEST_DATABASE_URL ?= postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/postgres?sslmode=disable
export DB_PORT

.PHONY: help check ci-go ci-web tools print-tool-versions \
        fmt fmt-check lint lint-fix vet test cover vuln types types-check \
        ui-install ui-fmt ui-fmt-check ui-lint ui-typecheck ui-test ui-deadcode ui-build ui-e2e webui-check ui-check \
        build build-linux run dev dev-backend dev-frontend \
        db-up db-down db-reset migrate migrate-down migrate-status psql \
        docker-build docker-run docker-down init clean

help: ## List targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ── Gate ────────────────────────────────────────────
check: ci-go ci-web ## The full gate (Go + frontend); what CI runs
	@echo "==> all checks passed"

ci-go: fmt-check vet lint types-check test ## Go half of the gate (needs `make db-up`)

# ui-build is in the gate because typecheck does not read index.html: an entry
# script pointing at a moved file passes lint, typecheck and every test.
ci-web: ui-check ui-build ## Frontend half of the gate

# ── Tools ───────────────────────────────────────────
$(GOLANGCI_LINT):
	@echo "==> installing golangci-lint $(GOLANGCI_LINT_VERSION)"
	@GOBIN=$(@D) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(AIR):
	@echo "==> installing air $(AIR_VERSION)"
	@GOBIN=$(@D) go install github.com/air-verse/air@$(AIR_VERSION)

$(GOVULNCHECK):
	@echo "==> installing govulncheck $(GOVULNCHECK_VERSION)"
	@GOBIN=$(@D) go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

$(GOTESTSUM):
	@echo "==> installing gotestsum $(GOTESTSUM_VERSION)"
	@GOBIN=$(@D) go install gotest.tools/gotestsum@$(GOTESTSUM_VERSION)

tools: $(GOLANGCI_LINT) $(AIR) $(GOVULNCHECK) $(GOTESTSUM) ## Install pinned dev tools into ./.tools

print-tool-versions: ## Print the pinned tool versions
	@echo "go $(GOTOOLCHAIN)"
	@echo "golangci-lint $(GOLANGCI_LINT_VERSION)"
	@echo "air $(AIR_VERSION)"
	@echo "govulncheck $(GOVULNCHECK_VERSION)"
	@echo "gotestsum $(GOTESTSUM_VERSION)"

# ── Go ──────────────────────────────────────────────
fmt: $(GOLANGCI_LINT) ## Format Go (gofumpt + goimports)
	@$(GOLANGCI_LINT) fmt

fmt-check: $(GOLANGCI_LINT) ## Fail if Go formatting is needed
	@$(GOLANGCI_LINT) fmt --diff

lint: $(GOLANGCI_LINT) ## golangci-lint
	@$(GOLANGCI_LINT) run $(PKGS)

lint-fix: $(GOLANGCI_LINT) ## golangci-lint with autofix
	@$(GOLANGCI_LINT) run --fix $(PKGS)

vet: ## go vet
	@go vet $(PKGS)

test: $(GOTESTSUM) ## Go tests, race + cover (needs `make db-up`)
	@$(GOTESTSUM) --format pkgname --format-hide-empty-pkg -- -race -cover -count=1 $(PKGS)

cover: ## Go coverage summary
	@go test -race -coverprofile=coverage.out $(PKGS) >/dev/null && go tool cover -func=coverage.out | tail -1

vuln: $(GOVULNCHECK) ## Scan dependencies and the toolchain for known vulnerabilities
	@$(GOVULNCHECK) $(PKGS)

types: ## Regenerate web/src/lib/wire.ts from internal/wire
	@go tool tygo generate

types-check: ## Fail if the generated TypeScript is stale
	@cp $(WEB_DIR)/src/lib/wire.ts $(WEB_DIR)/src/lib/wire.ts.check
	@$(MAKE) --no-print-directory types
	@if ! diff -q $(WEB_DIR)/src/lib/wire.ts.check $(WEB_DIR)/src/lib/wire.ts >/dev/null; then \
		echo "!! web/src/lib/wire.ts is stale: run 'make types' and commit the result"; \
		diff -u $(WEB_DIR)/src/lib/wire.ts.check $(WEB_DIR)/src/lib/wire.ts || true; \
		rm -f $(WEB_DIR)/src/lib/wire.ts.check; exit 1; \
	fi
	@rm -f $(WEB_DIR)/src/lib/wire.ts.check

# ── Frontend (yarn berry via corepack) ──────────────
ui-install: ## Install frontend deps (immutable lockfile)
	@cd $(WEB_DIR) && $(YARN) install --immutable

ui-fmt: ## Format the frontend
	@cd $(WEB_DIR) && $(YARN) format

ui-fmt-check: ## Fail if frontend formatting is needed
	@cd $(WEB_DIR) && $(YARN) format:check

ui-lint: ## ESLint, zero warnings
	@cd $(WEB_DIR) && $(YARN) lint

ui-typecheck: ## tsc
	@cd $(WEB_DIR) && $(YARN) typecheck

ui-test: ## vitest
	@cd $(WEB_DIR) && $(YARN) test

ui-deadcode: ## knip: unused files, deps and exports
	@cd $(WEB_DIR) && $(YARN) deadcode

ui-check: ui-fmt-check ui-lint ui-typecheck ui-test ui-deadcode ## Every frontend check except the build

ui-e2e: ## Playwright against a running app (E2E_BASE_URL, default :8080)
	@cd $(WEB_DIR) && $(YARN) test:e2e

ui-build: ## Build the frontend into the Go embed directory
	@cd $(WEB_DIR) && $(YARN) build
	@$(MAKE) --no-print-directory webui-check

# Refuses a bundle that is the placeholder alone, or whose shell references
# assets relatively: served from /notes/3 that resolves to /notes/assets/...,
# gets the shell back as text/html, and the page is blank while answering 200.
webui-check: ## Refuse a placeholder-only or relatively-referenced bundle
	@test -f $(WEBUI_DIR)/index.html || { echo "!! $(WEBUI_DIR) holds only the placeholder; run 'make ui-build'"; exit 1; }
	@grep -q '"/assets/' $(WEBUI_DIR)/index.html || { echo "!! index.html has no absolute /assets/ reference; vite base must stay '/'"; exit 1; }
	@test -f $(WEBUI_DIR)/.keep || { echo "!! $(WEBUI_DIR)/.keep is missing; web/public/.keep must exist"; exit 1; }

# ── Build ───────────────────────────────────────────
build: ui-build ## Build bin/starter and bin/starter-migrate (frontend embedded)
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/ ./cmd/...

build-linux: ui-build ## Cross-build linux/amd64 into bin/linux-amd64/
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/linux-amd64/ ./cmd/...

docker-build: ## Build the container image ($(IMAGE))
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

# The compose file declares POSTGRES_PASSWORD required, so even `down` has to
# be handed one; the value is irrelevant to stopping.
DEPLOY_COMPOSE := POSTGRES_PASSWORD=$${POSTGRES_PASSWORD:-change-me} docker compose -f deploy/compose.yml

docker-run: ## Run the app and its database from deploy/compose.yml (Ctrl-C stops)
	$(DEPLOY_COMPOSE) up --build

docker-down: ## Stop the deploy stack and delete its volume
	$(DEPLOY_COMPOSE) down -v

# ── Local development ───────────────────────────────
# Migrations apply with `make migrate`, never on air's restart: writing a
# migration and applying it are two decisions.
dev: $(AIR) db-up migrate ## Go (air) + Vite with hot reload; Ctrl-C stops both
	@trap 'kill 0' INT TERM EXIT; \
	  LISTEN_ADDR=127.0.0.1:8080 $(AIR) & \
	  (cd $(WEB_DIR) && $(YARN) dev) & \
	  wait

dev-backend: $(AIR) db-up migrate ## Just the Go server under air
	@LISTEN_ADDR=127.0.0.1:8080 $(AIR)

dev-frontend: ## Just the Vite dev server, proxying /api/v1 to :8080
	@cd $(WEB_DIR) && $(YARN) dev

run: ## Run the server once against the dev database
	go run ./cmd/$(APP)

# ── Database ────────────────────────────────────────
db-up: ## Start the dev Postgres and wait for it
	@docker compose up -d --wait db
	@echo "==> postgres ready on 127.0.0.1:$(DB_PORT)"

db-down: ## Stop Postgres, keep its data
	@docker compose down

db-reset: ## Stop Postgres and delete its volume
	@docker compose down -v

migrate: ## Apply pending migrations
	@go run ./cmd/$(APP)-migrate up

migrate-down: ## Roll back one migration
	@go run ./cmd/$(APP)-migrate down

migrate-status: ## List migrations
	@go run ./cmd/$(APP)-migrate status

psql: ## Shell on the dev database
	@docker compose exec db psql -U $(APP) -d $(APP)

# ── Project ─────────────────────────────────────────
init: ## Rename this template: make init NAME=myapp MODULE=github.com/you/myapp
	@./scripts/init.sh "$(NAME)" "$(MODULE)"

clean: ## Remove build output
	rm -rf bin tmp coverage.out
	find $(WEBUI_DIR) -mindepth 1 ! -name .keep -exec rm -rf {} +

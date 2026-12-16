# homedashboard: Go API + Mantine UI in one binary, Postgres behind it.
#
# `make check` is the gate. It is what CI runs and what must be green before a
# push. CI calls these same targets rather than restating them, so the gate and
# the local run cannot drift apart.

SHELL := /bin/bash
.DEFAULT_GOAL := help

APP     := homedashboard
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
# dodge a system Postgres. The tests never use it: they have a server of
# their own (test-db, below).
#
# Several checkouts share that one Postgres, and each has its own database
# and ports without anyone setting them. The main checkout has the
# household's: the database homedashboard, the server on 8080, Vite on 5173.
# A worktree has a database named for its folder and a pair of ports from a
# slot its folder name hashes to (1 to 200), the same every time:
#
#   ../worktrees/goals-p3.4  ->  homedashboard_goals_p3_4, 127.0.0.1:81xx, 52xx
#
# `make ports` prints them. Exporting DEV_DB, LISTEN_ADDR or VITE_PORT still
# wins. Two folders can hash to one slot; `make dev` then refuses to start
# on a port that is taken, and says which.
#
# DEV_DB is the database `make migrate`, `make seed`, `make dev`, `make run`
# and `make psql` use. LISTEN_ADDR is where the Go server binds in
# development. VITE_PORT is the Vite dev server's port, and the one to open in
# a browser under `make dev`.
CHECKOUT := $(notdir $(CURDIR))
# A worktree's .git is a file; only the main checkout's is a directory.
IS_MAIN  := $(if $(wildcard .git/HEAD),yes,)
SLOT     := $(shell echo $$(( $$(printf %s '$(CHECKOUT)' | cksum | cut -d' ' -f1) % 200 + 1 )))
DB_PORT     ?= 5440
DEV_DB      ?= $(if $(IS_MAIN),$(APP),$(APP)_$(shell printf %s '$(CHECKOUT)' | tr 'A-Z' 'a-z' | tr -c 'a-z0-9' '_' | cut -c1-44))
LISTEN_ADDR ?= 127.0.0.1:$(if $(IS_MAIN),8080,$(shell echo $$(( 8100 + $(SLOT) ))))
VITE_PORT   ?= $(if $(IS_MAIN),5173,$(shell echo $$(( 5200 + $(SLOT) ))))
LISTEN_PORT := $(lastword $(subst :, ,$(LISTEN_ADDR)))
export DATABASE_URL      ?= postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/$(DEV_DB)?sslmode=disable
export DB_PORT

# The tests' Postgres: the compose service test-db, one server for every
# checkout, in memory, on TEST_DB_PORT, and never the dev one. `make test`
# starts it; each test makes and drops a database of its own on it, and
# storetest refuses any server that is not a test server.
TEST_DB_PORT ?= 5450
export TEST_DATABASE_URL ?= postgres://$(APP):$(APP)@127.0.0.1:$(TEST_DB_PORT)/postgres?sslmode=disable
export TEST_DB_PORT
TEST_DB := docker compose --progress quiet -p $(APP)-test --profile test

# The browser test (`make ui-e2e`) has a database and a port of its own, both
# derived from the checkout's, so it never touches DEV_DB or a server someone
# has running, and two checkouts can run it at once.
E2E_DB   ?= $(DEV_DB)_e2e
E2E_ADDR ?= 127.0.0.1:$(shell echo $$(( $(LISTEN_PORT) + 1000 )))
E2E_DATABASE_URL := postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/$(E2E_DB)?sslmode=disable

# What the dev targets hand the Go server and Vite. Not exported to every
# target: a test must not inherit a developer's listen address.
#
# Under `make dev` the UI a browser opens is Vite's, so enrol links and their
# QR codes have to name Vite's address, not the Go server's: that is
# DEV_PUBLIC_URL, given to `dev`, `dev-backend` and `seed`. `make run` serves
# the bundle embedded in the binary and keeps the server's own address.
DEV_PUBLIC_URL ?= http://localhost:$(VITE_PORT)
DEV_SERVER_ENV := LISTEN_ADDR=$(LISTEN_ADDR)
DEV_LOOP_ENV   := $(DEV_SERVER_ENV) PUBLIC_URL=$(DEV_PUBLIC_URL) WAIT_FOR_MIGRATIONS=true
DEV_VITE_ENV   := VITE_PORT=$(VITE_PORT) VITE_PROXY_TARGET=http://$(LISTEN_ADDR)

# psql inside the dev database's container, as its superuser. The compose
# project is named, so this finds the one shared container from any checkout.
DB_ADMIN := docker compose exec -T db

# port-free stops a recipe when something already listens on a port: another
# checkout's server on the same slot, or one left running.
port-free = if (exec 3<>/dev/tcp/127.0.0.1/$(1)) 2>/dev/null; then \
	echo "!! port $(1) is taken: another checkout or a server left running. Stop it, or export $(2)=... (see make ports)"; exit 1; fi

.PHONY: help check ci-go ci-web tools print-tool-versions \
        fmt fmt-check lint lint-fix vet test cover vuln types types-check openapi catalogue migrations-lock test-db-up test-db-down \
        ui-install ui-fmt ui-fmt-check ui-lint ui-typecheck ui-test ui-deadcode ui-build ui-e2e webui-check ui-check \
        build build-linux run preview dev dev-backend dev-frontend \
        db-up db-down db-reset db-create db-recreate db-list db-drop dev-db-name-check ports \
        migrate migrate-down migrate-status seed psql \
        docker-build docker-run docker-down clean

help: ## List targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ── Gate ────────────────────────────────────────────
check: ci-go ci-web ## The full gate (Go + frontend); what CI runs
	@echo "==> all checks passed"

ci-go: fmt-check vet lint types-check test ## Go half of the gate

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

# The summary shows a test that the race detector failed, but not the race:
# the report of which goroutines touched what goes to the package's output,
# which the summary leaves out. The detector writes each report to a file
# under RACE_DIR as well, and a failed run prints them.
RACE_DIR := $(CURDIR)/.tools/races

test: $(GOTESTSUM) test-db-up ## Go tests, race + cover, on the shared test Postgres
	@rm -rf $(RACE_DIR) && mkdir -p $(RACE_DIR)
	@GORACE="log_path=$(RACE_DIR)/report" $(GOTESTSUM) --format pkgname --format-hide-empty-pkg -- -race -cover -count=1 $(PKGS) || { \
	  for f in $(RACE_DIR)/report.*; do [ -e "$$f" ] && { echo "==> race report $$f"; cat "$$f"; }; done; exit 1; }

cover: test-db-up ## Go coverage summary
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

openapi: test-db-up ## Rewrite api/openapi.json and web/src/lib/routes.ts from the routes; `make test` fails when it is stale
	@UPDATE_OPENAPI=1 go test ./internal/httpapi -run '^TestOpenAPIDocumentIsCommitted$$' -count=1 >/dev/null
	@echo "==> wrote api/openapi.json and web/src/lib/routes.ts"

migrations-lock: test-db-up ## Record new migrations in migrations.lock; `make test` fails when one that is recorded changes
	@UPDATE_MIGRATIONS_LOCK=1 go test ./internal/store -run '^TestShippedMigrationsNeverChange$$' -count=1 >/dev/null
	@echo "==> wrote internal/store/migrations/migrations.lock"

test-db-up: ## Start the shared test Postgres (in memory) if it is not running, and wait for it
	@$(TEST_DB) up -d --wait --no-recreate test-db

test-db-down: ## Throw the shared test Postgres away (fails every test run in progress, in every checkout)
	@$(TEST_DB) down
	@echo "==> removed the test postgres"

catalogue: ## Rewrite docs/catalogue.json from the modules; `make ui-test` fails when it is stale
	@cd $(WEB_DIR) && $(YARN) vitest run src/app/catalogue.test.ts --update >/dev/null
	@echo "==> wrote docs/catalogue.json"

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

# Playwright starts bin/homedashboard itself (web/playwright.config.ts) on
# E2E_ADDR against E2E_DB, which is created empty here and dropped afterwards
# whether the tests pass or not. E2E_DB goes into SQL as an identifier, so it
# has to look like one. E2E_VERBOSE=1 shows the server's log.
ui-e2e: build ## Playwright against the real binary on a scratch database (needs `make db-up`)
	@[[ "$(E2E_DB)" =~ ^[a-z_][a-z0-9_]{0,62}$$ && "$(E2E_DB)" != "$(DEV_DB)" ]] || { echo "!! E2E_DB must be a lower-case identifier other than DEV_DB, got '$(E2E_DB)'"; exit 1; }
	@$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(E2E_DB)
	@$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(E2E_DB)
	@cd $(WEB_DIR) && E2E_BIN=$(CURDIR)/bin/$(APP) E2E_DATABASE_URL='$(E2E_DATABASE_URL)' E2E_ADDR=$(E2E_ADDR) $(YARN) test:e2e; \
	  status=$$?; cd $(CURDIR) && $(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(E2E_DB); exit $$status

ui-build: ## Build the frontend into the Go embed directory
	@cd $(WEB_DIR) && $(YARN) build
	@$(MAKE) --no-print-directory webui-check

# Refuses a bundle that is the placeholder alone, or whose shell references
# assets relatively: served from /admin/people that resolves to
# /admin/assets/..., gets the shell back as text/html, and the page is blank
# while answering 200.
webui-check: ## Refuse a placeholder-only or relatively-referenced bundle
	@test -f $(WEBUI_DIR)/index.html || { echo "!! $(WEBUI_DIR) holds only the placeholder; run 'make ui-build'"; exit 1; }
	@grep -q '"/assets/' $(WEBUI_DIR)/index.html || { echo "!! index.html has no absolute /assets/ reference; vite base must stay '/'"; exit 1; }
	@test -f $(WEBUI_DIR)/.keep || { echo "!! $(WEBUI_DIR)/.keep is missing; web/public/.keep must exist"; exit 1; }

# ── Build ───────────────────────────────────────────
build: ui-build ## Build bin/homedashboard and bin/homedashboard-migrate (frontend embedded)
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
ports: ## This checkout's dev database and ports
	@echo "checkout     $(CHECKOUT)$(if $(IS_MAIN), (main),)"
	@echo "DEV_DB       $(DEV_DB)"
	@echo "LISTEN_ADDR  $(LISTEN_ADDR)"
	@echo "VITE_PORT    $(VITE_PORT)   (open http://localhost:$(VITE_PORT), or this machine's address from another device, under make dev)"
	@echo "E2E          $(E2E_DB) on $(E2E_ADDR)"

dev: $(AIR) db-up db-create migrate ## Go (air) on LISTEN_ADDR + Vite on VITE_PORT, hot reload; Ctrl-C stops both
	@$(call port-free,$(LISTEN_PORT),LISTEN_ADDR)
	@$(call port-free,$(VITE_PORT),VITE_PORT)
	@trap 'kill 0' INT TERM EXIT; \
	  $(DEV_LOOP_ENV) $(AIR) & \
	  (cd $(WEB_DIR) && $(DEV_VITE_ENV) $(YARN) dev) & \
	  wait

dev-backend: $(AIR) db-up db-create migrate ## Just the Go server under air, on LISTEN_ADDR
	@$(call port-free,$(LISTEN_PORT),LISTEN_ADDR)
	@$(DEV_LOOP_ENV) $(AIR)

dev-frontend: ## Just the Vite dev server on VITE_PORT, proxying /api/v1 to LISTEN_ADDR
	@$(call port-free,$(VITE_PORT),VITE_PORT)
	@cd $(WEB_DIR) && $(DEV_VITE_ENV) $(YARN) dev

run: ## Run the server once against the dev database, on LISTEN_ADDR
	@$(call port-free,$(LISTEN_PORT),LISTEN_ADDR)
	$(DEV_SERVER_ENV) go run ./cmd/$(APP)

# make dev sends a page as some 430 files and 30 MB, unminified, which is slow
# from a phone or a tablet. This is the built page instead (a dozen files,
# 2.4 MB), served by the Go server itself on VITE_PORT and every address, so
# the same address and OAuth redirect as make dev work. No hot reload.
preview: ui-build db-up db-create migrate ## Build the page and serve it like make dev would, quickly enough for another device
	@$(call port-free,$(VITE_PORT),VITE_PORT)
	LISTEN_ADDR=0.0.0.0:$(VITE_PORT) PUBLIC_URL=$(DEV_PUBLIC_URL) go run ./cmd/$(APP)

# SEED_ARGS passes flags through: make seed SEED_ARGS="--reset --theme everyday"
# The enrol link it prints is for `make dev` (DEV_PUBLIC_URL). For `make run`,
# open the same link on LISTEN_ADDR instead: the token after the # is the same.
seed: ## Fill the dev database with the sample family (SEED_ARGS="--reset")
	@$(DEV_LOOP_ENV) go run ./cmd/$(APP) seed $(SEED_ARGS)

# ── Database ────────────────────────────────────────
# One Postgres container serves every checkout's dev database. db-down and
# db-reset take it away from all of them at once; db-create and db-recreate
# touch DEV_DB only. The tests are never on it.
db-up: ## Start the dev Postgres and wait for it
	@docker compose up -d --wait db
	@echo "==> postgres ready on 127.0.0.1:$(DB_PORT)"

db-down: ## Stop Postgres, keep its data (stops it for every checkout)
	@docker compose down

db-reset: ## Stop Postgres and delete its volume (every checkout's databases)
	@docker compose down -v

# DEV_DB goes into SQL as an identifier, so it has to look like one.
dev-db-name-check:
	@[[ "$(DEV_DB)" =~ ^[a-z_][a-z0-9_]{0,62}$$ ]] || { echo "!! DEV_DB must be a lower-case identifier, got '$(DEV_DB)'"; exit 1; }
	@[[ "$(DEV_DB)" != postgres && "$(DEV_DB)" != template0 && "$(DEV_DB)" != template1 ]] || { echo "!! DEV_DB cannot be '$(DEV_DB)'"; exit 1; }

db-create: dev-db-name-check ## Create the DEV_DB database when it is missing
	@if [ "$$($(DB_ADMIN) psql -U $(APP) -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname = '$(DEV_DB)'")" = 1 ]; then \
		echo "==> database $(DEV_DB) exists"; \
	else \
		$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(DEV_DB) && echo "==> created database $(DEV_DB)"; \
	fi

db-recreate: dev-db-name-check ## Drop and recreate DEV_DB only, then migrate it
	@$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(DEV_DB)
	@$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(DEV_DB)
	@echo "==> recreated database $(DEV_DB)"
	@$(MAKE) --no-print-directory migrate

migrate: ## Apply pending migrations to DEV_DB
	@go run ./cmd/$(APP)-migrate up

migrate-down: ## Roll back one migration on DEV_DB
	@go run ./cmd/$(APP)-migrate down

migrate-status: ## List migrations on DEV_DB
	@go run ./cmd/$(APP)-migrate status

db-list: ## Every database on the dev Postgres, with its size
	@$(DB_ADMIN) psql -U $(APP) -d postgres -c "SELECT datname AS database, pg_size_pretty(pg_database_size(datname)) AS size FROM pg_database WHERE NOT datistemplate AND datname <> 'postgres' ORDER BY datname"

# The household's own database is never dropped from here: db-reset is the
# one way to lose it, and it says so.
db-drop: ## Drop one database from the dev Postgres: make db-drop DB=homedashboard_goals_p3_4
	@[[ "$(DB)" =~ ^[a-z_][a-z0-9_]{0,62}$$ ]] || { echo "!! say which: make db-drop DB=<name> (see make db-list)"; exit 1; }
	@[[ "$(DB)" != "$(APP)" && "$(DB)" != postgres && "$(DB)" != template0 && "$(DB)" != template1 ]] || { echo "!! $(DB) is not dropped from here"; exit 1; }
	@$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(DB)
	@echo "==> dropped database $(DB)"

psql: ## Shell on DEV_DB
	@docker compose exec db psql -U $(APP) -d $(DEV_DB)

# ── Project ─────────────────────────────────────────
clean: ## Remove build output
	rm -rf bin tmp coverage.out
	find $(WEBUI_DIR) -mindepth 1 ! -name .keep -exec rm -rf {} +

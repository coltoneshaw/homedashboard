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

# CI runs the Go tests as two jobs. Group A is listed here; group B is every
# package in PKGS that is not in A, computed, so a new package is tested
# without anyone adding it. go-groups-check fails the gate if the two are not
# exactly PKGS or overlap.
GO_TEST_A := ./internal/httpapi ./internal/idle ./internal/movies ./internal/auth ./internal/money/... ./internal/calendar ./internal/tasks
# How many test packages run at once (go test -p). Empty means one per core. CI
# sets it: a package under -race holds about 4.6 GB, and the runner has 16 GB
# with the in-memory test database (a 3 GB or larger tmpfs) beside it.
TEST_P ?=
TEST_P_FLAG = $(if $(TEST_P),-p $(TEST_P))
# The static group runs in CI's go-static job on every pull request, with no
# database, because it reads files from both sides of the repo (buildtest
# reads every tracked file). ci-changes.sh relies on it running every time.
GO_TEST_STATIC := ./internal/buildtest
# Shell text that prints group B's import paths, one per line.
go-group-b = comm -23 <(go list $(PKGS) | sort) <(go list $(GO_TEST_A) $(GO_TEST_STATIC) | sort)

# CI runs the frontend tests as this many shards (vitest --shard=i/N). The
# matrix in ci.yml lists the same count and a buildtest holds the two equal.
WEB_SHARDS := 4

# CI runs the browser test as this many jobs, each on its own runner with its
# own binary, server and database. The e2e-test matrix in ci.yml lists the same
# count and a buildtest holds the two equal. Job i runs the files of
# E2E_FILES_i (make ui-e2e SHARD=i/N), on all three projects, and these lists
# are the one place that says which. They are balanced by hand, by time:
# layoutDays alone takes about as long as either other job. A new spec file
# goes in one of them, or ui-e2e-shards-check fails.
E2E_SHARDS := 3

E2E_FILES_1 := e2e/layoutDays.spec.ts
E2E_FILES_2 := e2e/layout.spec.ts e2e/layoutMeasure.spec.ts e2e/calendar.spec.ts e2e/today.spec.ts
E2E_FILES_3 := e2e/loadAgain.spec.ts e2e/drawnAfterUpdate.spec.ts e2e/journeys.spec.ts \
  e2e/kidGate.spec.ts e2e/money.spec.ts e2e/phoneFit.spec.ts e2e/selfUpdate.spec.ts \
  e2e/smoke.spec.ts e2e/tileSpan.spec.ts
# The numbers of the jobs, and the i of SHARD=i/N.
e2e-jobs = $(shell seq 1 $(E2E_SHARDS))
e2e-job = $(firstword $(subst /, ,$(SHARD)))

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
override TOOLS_DIR := $(CURDIR)/.tools
GOLANGCI_LINT_VERSION := v2.16.0
AIR_VERSION           := v1.67.6
GOVULNCHECK_VERSION   := v1.11.0
GOTESTSUM_VERSION     := v1.13.0
KUSTOMIZE_VERSION     := v5.8.3
KUBECONFORM_VERSION   := v0.7.0
HELM_VERSION          := v3.19.0
# The Kubernetes version the manifests are checked against. One variable: set
# it to the minor of the cluster the manifests are copied to.
override K8S_VERSION           := 1.35.0
# The commit of yannh/kubernetes-json-schema the Kubernetes schemas come from.
override K8S_SCHEMA_COMMIT     := d1c4696e4196b30341bd6831f1eaead0585ce936
# The commit of datreeio/CRDs-catalog the CloudNativePG and Traefik schemas
# come from. Bump it to take a newer CRD.
override CRDS_CATALOG_COMMIT   := 949aa8790a8382b195262b7b0655f7c91989fb62
# Each tool lives in a directory named for its version, so bumping a pin is a
# new path and Make installs it; an old binary on disk can never satisfy a new
# pin.
GOLANGCI_LINT := $(TOOLS_DIR)/golangci-lint-$(GOLANGCI_LINT_VERSION)/golangci-lint
AIR           := $(TOOLS_DIR)/air-$(AIR_VERSION)/air
GOVULNCHECK   := $(TOOLS_DIR)/govulncheck-$(GOVULNCHECK_VERSION)/govulncheck
GOTESTSUM     := $(TOOLS_DIR)/gotestsum-$(GOTESTSUM_VERSION)/gotestsum
KUSTOMIZE     := $(TOOLS_DIR)/kustomize-$(KUSTOMIZE_VERSION)/kustomize
KUBECONFORM   := $(TOOLS_DIR)/kubeconform-$(KUBECONFORM_VERSION)/kubeconform
HELM          := $(TOOLS_DIR)/helm-$(HELM_VERSION)/helm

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
# A worker (a person or an agent working beside others) picks a slot on
# purpose instead: WORKER=1 to 9, exported once or given on the command line.
# It works the same in any checkout, the main one included, and gives the
# worker its own dev database, ports and test server, in ranges no hashed
# slot reaches:
#
#   WORKER=2  ->  homedashboard_w2, 127.0.0.1:8402, Vite 5402, browser test 9402,
#                 test server homedashboard-test-w2 on 5462
#
# With WORKER set the checkout is never the main one: not the household's
# database, not 8080, not 5173, and the dev targets refuse them (worker-guard),
# and db-down and db-reset refuse to touch the shared dev Postgres. Unset,
# nothing changes.
#
# DEV_DB is the database `make migrate`, `make seed`, `make dev`, `make run`
# and `make psql` use. LISTEN_ADDR is where the Go server binds in
# development. VITE_PORT is the Vite dev server's port, and the one to open in
# a browser under `make dev`.
WORKER ?=
ifneq ($(strip $(WORKER)),)
ifeq ($(and $(filter 1,$(words $(WORKER))),$(filter 1 2 3 4 5 6 7 8 9,$(WORKER))),)
$(error WORKER must be one number from 1 to 9, got '$(WORKER)'. Unset it to use this checkout's own database and ports)
endif
endif
WORKER := $(strip $(WORKER))
# With -i (or i in MAKEFLAGS) make ignores a failed command and carries on, so
# a worker never runs with it.
ifneq ($(WORKER),)
ifneq ($(findstring i,$(firstword -$(MAKEFLAGS))),)
$(error WORKER=$(WORKER) does not run with -i or --ignore-errors: a refusal would be ignored. Run make without it)
endif
# APP names the household's database and its role, and TEST_DB_PROJECT the
# compose project test-db-down stops, so a worker cannot set either.
ifneq ($(origin APP),file)
$(error WORKER=$(WORKER) but APP is set from outside the Makefile. Unset it)
endif
ifneq ($(origin TEST_DB_PROJECT),undefined)
$(error WORKER=$(WORKER) but TEST_DB_PROJECT is set. Unset it: the worker's own is $(APP)-test-w$(WORKER))
endif
endif
# The household's database. override: no value from outside changes it.
override HOUSEHOLD_DB := homedashboard
CHECKOUT := $(notdir $(CURDIR))
# A worktree's .git is a file; only the main checkout's is a directory. A
# worker is never the main checkout, wherever it works.
IS_MAIN  := $(if $(WORKER),,$(if $(wildcard .git/HEAD),yes,))
SLOT     := $(shell echo $$(( $$(printf %s '$(CHECKOUT)' | cksum | cut -d' ' -f1) % 200 + 1 )))
DB_PORT     ?= 5440
DEV_DB      ?= $(if $(WORKER),$(APP)_w$(WORKER),$(if $(IS_MAIN),$(APP),$(APP)_$(shell printf %s '$(CHECKOUT)' | tr 'A-Z' 'a-z' | tr -c 'a-z0-9' '_' | cut -c1-44)))
LISTEN_ADDR ?= 127.0.0.1:$(if $(WORKER),$(shell echo $$(( 8400 + $(WORKER) ))),$(if $(IS_MAIN),8080,$(shell echo $$(( 8100 + $(SLOT) )))))
VITE_PORT   ?= $(if $(WORKER),$(shell echo $$(( 5400 + $(WORKER) ))),$(if $(IS_MAIN),5173,$(shell echo $$(( 5200 + $(SLOT) )))))
# Each value is fixed once, here, so a check and the command after it always
# see the same text, whatever was supplied.
override DB_PORT     := $(DB_PORT)
override DEV_DB      := $(DEV_DB)
override LISTEN_ADDR := $(LISTEN_ADDR)
override VITE_PORT   := $(VITE_PORT)
LISTEN_PORT := $(lastword $(subst :, ,$(LISTEN_ADDR)))

# The stand-in outside systems (cmd/mock, made-up data) follow the same
# scheme as the ports above: a worker's is 8500 + WORKER, the main checkout's
# is 8590, any other checkout's is 8600 + its slot.
MOCK_ADDR ?= 127.0.0.1:$(if $(WORKER),$(shell echo $$(( 8500 + $(WORKER) ))),$(if $(IS_MAIN),8590,$(shell echo $$(( 8600 + $(SLOT) )))))
override MOCK_ADDR := $(MOCK_ADDR)
MOCK_PORT := $(lastword $(subst :, ,$(MOCK_ADDR)))

# Value checks, all make functions, so a value checked with them never reaches
# a shell. Each is yes or empty.
#   exact      one word, no surrounding whitespace
#   is-port    1 to 5 digits, no leading zero (08080 would be 8080 to Go and Vite)
#   is-ident   a lower-case identifier of at most 63 characters
#   is-addr    host characters, a colon and a port, like 127.0.0.1:8402
#   is-sha     a full commit sha: 40 lower-case hex digits
#   is-shard   i/N, two numbers like is-port, as playwright --shard takes
#   is-pages   paths joined by commas, like /today,/boards/kitchen
#   is-stamp   a date and a time to the minute, like 2027-01-03T09:00
#   is-count   a whole number, 1 or more: digits, no leading zero
override comma  := ,
override DIGITS := 0 1 2 3 4 5 6 7 8 9
override LOWER  := a b c d e f g h i j k l m n o p q r s t u v w x y z
override UPPER  := A B C D E F G H I J K L M N O P Q R S T U V W X Y Z
override drop-chars = $(if $(2),$(call drop-chars,$(subst $(firstword $(2)),,$(1)),$(wordlist 2,$(words $(2)),$(2))),$(1))
override spread     = $(if $(2),$(call spread,$(subst $(firstword $(2)),$(firstword $(2)) ,$(1)),$(wordlist 2,$(words $(2)),$(2))),$(1))
override exact      = $(if $(and $(filter 1,$(words $(1))),$(if $(subst $(strip $(1)),,$(1)),,yes)),yes)
override is-port    = $(if $(and $(call exact,$(1)),$(if $(call drop-chars,$(1),$(DIGITS)),,yes),$(filter-out 0%,$(1))),$(if $(word 6,$(call spread,$(1),$(DIGITS))),,yes))
override is-ident   = $(if $(and $(call exact,$(1)),$(if $(call drop-chars,$(1),$(LOWER) $(DIGITS) _),,yes),$(filter-out $(addsuffix %,$(DIGITS)),$(1))),$(if $(word 64,$(call spread,$(1),$(LOWER) $(DIGITS) _)),,yes))
override is-addr    = $(if $(and $(call exact,$(1)),$(findstring :,$(1)),$(if $(call drop-chars,$(1),$(LOWER) $(UPPER) $(DIGITS) . : - [ ]),,yes)),$(call is-port,$(lastword $(subst :, ,$(1)))))
override zero-digits = $(if $(2),$(call zero-digits,$(subst $(firstword $(2)),0,$(1)),$(wordlist 2,$(words $(2)),$(2))),$(1))
override is-stamp   = $(and $(call exact,$(1)),$(filter 0000-00-00T00:00,$(call zero-digits,$(1),$(DIGITS))))
override port-of    = $(lastword $(subst :, ,$(1)))
override HEX := $(DIGITS) a b c d e f
override is-shard   = $(and $(call exact,$(1)),$(filter $(1),$(firstword $(subst /, ,$(1)))/$(lastword $(subst /, ,$(1)))),$(filter 2,$(words $(subst /, ,$(1)))),$(call is-port,$(firstword $(subst /, ,$(1)))),$(call is-port,$(lastword $(subst /, ,$(1)))))
override is-sha     = $(if $(and $(call exact,$(1)),$(if $(call drop-chars,$(1),$(HEX)),,yes),$(word 40,$(call spread,$(1),$(HEX)))),$(if $(word 41,$(call spread,$(1),$(HEX))),,yes))
override is-count   = $(if $(and $(call exact,$(1)),$(if $(call drop-chars,$(1),$(DIGITS)),,yes),$(filter-out 0%,$(1))),yes)
override is-pages   = $(if $(and $(call exact,$(1)),$(filter /%,$(1)),$(if $(call drop-chars,$(1),$(LOWER) $(DIGITS) / $(comma) . _ -),,yes)),yes)

# With WORKER set, DATABASE_URL is always the one built here from DEV_DB, so
# worker-guard's check of DEV_DB covers it. One supplied from outside that
# differs is refused, never read: a URL can name a database in too many ways.
# DB_POOL_MAX caps each dev server's connection pool. Nothing else does:
# pgxpool's default is one connection per CPU, and the dev Postgres on a
# shared box has 100 for every checkout, worker and browser test run. It is a
# constant (override): nothing from outside make reaches the URLs built here.
override DB_POOL_MAX := 10
DEV_DATABASE_URL := postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/$(DEV_DB)?sslmode=disable&pool_max_conns=$(DB_POOL_MAX)
ifneq ($(WORKER),)
ifneq ($(origin DATABASE_URL),undefined)
ifneq ($(DATABASE_URL),$(DEV_DATABASE_URL))
$(error WORKER=$(WORKER) but DATABASE_URL is set from outside make. Unset it: make derives it from DEV_DB)
endif
endif
override DATABASE_URL := $(DEV_DATABASE_URL)
endif
export DATABASE_URL      ?= $(DEV_DATABASE_URL)
export DB_PORT

# The tests' Postgres: the compose service test-db, in memory, on
# TEST_DB_PORT, and never the dev one. Without WORKER it is one server every
# checkout shares (project homedashboard-test on 5450); a worker has one of its
# own (homedashboard-test-w<N> on 5460+N), so stopping it touches nobody else.
# `make test` starts it; each test makes and drops a database of its own on
# it, and storetest refuses any server whose cluster_name is not exactly
# TEST_DB_CLUSTER, so a worker's tests never run on another worker's server.
TEST_DB_PORT    ?= $(if $(WORKER),$(shell echo $$(( 5460 + $(WORKER) ))),5450)
TEST_DB_CLUSTER ?= $(APP)-test$(if $(WORKER),-w$(WORKER))
# override: the project test-db-down stops is never taken from the command
# line or the environment, with or without WORKER (without it, a stray value
# could stop the shared dev Postgres).
override TEST_DB_PROJECT := $(APP)-test$(if $(WORKER),-w$(WORKER))
export TEST_DATABASE_URL ?= postgres://$(APP):$(APP)@127.0.0.1:$(TEST_DB_PORT)/postgres?sslmode=disable
export TEST_DB_PORT
export TEST_DB_CLUSTER
TEST_DB := docker compose --progress quiet -p $(TEST_DB_PROJECT) --profile test

# The browser test (`make ui-e2e`) has a database and a port of its own, both
# derived from the checkout's, so it never touches DEV_DB or a server someone
# has running, and two checkouts can run it at once. The port is only worked
# out from a LISTEN_ADDR that ends in a port number; from anything else
# E2E_ADDR is left empty, and e2e-guard refuses it.
E2E_DB   ?= $(DEV_DB)_e2e
E2E_ADDR ?= $(if $(call is-port,$(LISTEN_PORT)),127.0.0.1:$(shell echo $$(( $(LISTEN_PORT) + 1000 ))))
override E2E_DB   := $(E2E_DB)
override E2E_ADDR := $(E2E_ADDR)
E2E_DATABASE_URL := postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/$(E2E_DB)?sslmode=disable&pool_max_conns=$(DB_POOL_MAX)
# The layout guard's other days (web/e2e/layoutDays.spec.ts) each seed a
# server of their own at that day, on this database beside E2E_DB.
E2E_DAY_DB := $(E2E_DB)_day
E2E_DAY_DATABASE_URL := postgres://$(APP):$(APP)@127.0.0.1:$(DB_PORT)/$(E2E_DAY_DB)?sslmode=disable&pool_max_conns=$(DB_POOL_MAX)
# The browser test's other servers listen at E2E_ADDR's port plus these:
# the evening clock (clock.ts), the restart server and its proxy
# (restart.ts) and the layout days (dayServer.ts). Read only after is-addr.
override e2e-ports = $(foreach o,100 200 300 400,$(shell echo $$(( $(call port-of,$(E2E_ADDR)) + $(o) ))))

# What the dev targets hand the Go server and Vite. Not exported to every
# target: a test must not inherit a developer's listen address.
#
# Under `make dev` the UI a browser opens is Vite's, so enroll links and their
# QR codes have to name Vite's address, not the Go server's: that is
# DEV_PUBLIC_URL, given to `dev`, `dev-backend` and `seed`. `make run` serves
# the bundle embedded in the binary and keeps the server's own address.
DEV_PUBLIC_URL ?= http://localhost:$(VITE_PORT)
# MOCK_<NAME>=yes for a name in MOCK_STANDINS (with `make mock` running) sets
# MOCK_<NAME>_URL, which reroutes that integration to its stand-in on MOCK_ADDR.
# Every stand-in in internal/modules has its name here (a buildtest test).
MOCK_STANDINS := YNAB GOOGLE IMMICH SEERR MEALIE HOME_ASSISTANT SPEECH HEAR READ STRAVA
# DRAIN_DELAY=0: no one routes to a dev server, and air's kill_delay is shorter
# than the default drain, so a restart would end in SIGKILL.
# The layout day: the moment the layout guard (web/e2e/clock.ts MORNING, a test
# holds the two equal) and the layout report measure at. It is the seed's own
# anchor, Monday 14 December 2026 at 07:30, a school morning: the seed lays its
# week around the Monday of the clock's week, so on any other day the same
# tiles hold other events and a result would mean something else each day.
# LAYOUT_DAY=yes stops the dev server's and the seed's clock there
# (`make dev LAYOUT_DAY=yes`); ui-layout-report seeds at it and refuses a
# server that is not.
override LAYOUT_NOW := 2026-12-14T07:30:00-06:00
override LAYOUT_DAY := $(filter yes,$(LAYOUT_DAY))
# DEV_NOW=2027-01-03T09:00 stops them at a day a worker names instead, read in
# the seed household's zone, for anything that depends on the date. The value
# is never expanded, and only the shape above reaches a shell, where date
# answers the zone's offset, or nothing for a day that does not exist.
override DEV_NOW := $(value DEV_NOW)
override dev-now-offset := $(if $(call is-stamp,$(DEV_NOW)),$(shell TZ=America/Chicago date -d '$(DEV_NOW)' +%:z 2>/dev/null))
override dev-now = $(if $(dev-now-offset),$(DEV_NOW):00$(dev-now-offset))
DEV_CLOCK_ENV := $(if $(LAYOUT_DAY)$(dev-now),APP_ENV=dev CLOCK_FIXED=$(if $(LAYOUT_DAY),$(LAYOUT_NOW),$(dev-now)))
DEV_SERVER_ENV := $(DEV_CLOCK_ENV) LISTEN_ADDR=$(LISTEN_ADDR) DRAIN_DELAY=0 $(strip $(foreach s,$(MOCK_STANDINS),$(if $(filter yes,$(MOCK_$(s))),MOCK_$(s)_URL=http://$(MOCK_ADDR))))
DEV_LOOP_ENV   := $(DEV_SERVER_ENV) PUBLIC_URL=$(DEV_PUBLIC_URL) WAIT_FOR_MIGRATIONS=true
DEV_VITE_ENV   := VITE_PORT=$(VITE_PORT) VITE_PROXY_TARGET=http://$(LISTEN_ADDR)

# The stand-ins (made-up data, no account) are served on MOCK_ADDR: `mock-ynab`
# YNAB's alone, `mock-google` Google Calendar's alone, `mock` all of them. Run
# the server beside them with `make run MOCK_YNAB=yes MOCK_HEAR=yes` and so on. The address
# is checked when a stand-in is asked for.
mock-addr-check = $(if $(strip $(foreach s,$(MOCK_STANDINS),$(filter yes,$(MOCK_$(s))))),$(if $(call is-addr,$(MOCK_ADDR)),,$(error MOCK_ADDR must be a host and a port, got '$(MOCK_ADDR)'. Unset it, see make ports)))

mock-ynab: ## Serve the stand-in YNAB on MOCK_ADDR (make ports)
	@$(if $(call is-addr,$(MOCK_ADDR)),,$(error MOCK_ADDR must be a host and a port, got '$(MOCK_ADDR)'. Unset it, see make ports))$(call port-free,$(MOCK_PORT),MOCK_ADDR)
	go run ./cmd/mock ynab -addr $(MOCK_ADDR)

mock-google: ## Serve the stand-in Google Calendar on MOCK_ADDR (make ports)
	@$(if $(call is-addr,$(MOCK_ADDR)),,$(error MOCK_ADDR must be a host and a port, got '$(MOCK_ADDR)'. Unset it, see make ports))$(call port-free,$(MOCK_PORT),MOCK_ADDR)
	go run ./cmd/mock google -addr $(MOCK_ADDR)

mock: ## Serve every stand-in together on MOCK_ADDR (make ports)
	@$(if $(call is-addr,$(MOCK_ADDR)),,$(error MOCK_ADDR must be a host and a port, got '$(MOCK_ADDR)'. Unset it, see make ports))$(call port-free,$(MOCK_PORT),MOCK_ADDR)
	go run ./cmd/mock all -addr $(MOCK_ADDR)

# psql inside the dev database's container, as its superuser. The compose
# project is named, so this finds the one shared container from any checkout.
DB_ADMIN := docker compose exec -T db

# port-free stops a recipe when something already listens on a port: another
# checkout's server on the same slot, or one left running.
port-free = if (exec 3<>/dev/tcp/127.0.0.1/$(1)) 2>/dev/null; then \
	echo "!! port $(1) is taken: another checkout or a server left running. Stop it, or export $(2)=... (see make ports)"; exit 1; fi

.PHONY: help api-walk check ci-go ci-go-static ci-web ci-web-static test-a test-b test-static go-groups-check ci-changes ui-shards-check ui-e2e-shards-check ui-e2e-browser tools print-tool-versions \
        k8s-check k8s-images-check k8s-schemas-refresh fmt fmt-check lint lint-fix vet test cover vuln types types-check openapi catalogue migrations-lock test-db-up test-db-down \
        ui-install ui-fmt ui-fmt-check ui-lint ui-typecheck ui-test ui-test-changed ui-deadcode ui-build ui-bundle ui-e2e ui-layout-report webui-check ui-check \
        build build-bundled build-linux run dev dev-backend dev-frontend \
        db-up db-down db-reset db-create db-recreate db-list db-drop dev-db-name-check ports mock-ynab mock-google mock worker-guard e2e-guard \
        migrate migrate-down migrate-status seed psql \
        docker-build docker-run docker-down compose-smoke compose-https-proof smoke-guard clean

help: ## List targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

# ── Gate ────────────────────────────────────────────
check: ci-go ci-web ## The full gate (Go + frontend); what CI runs
	@echo "==> all checks passed"

ci-go: ci-go-static test ## Go half of the gate

# What CI's go-static job runs: no database. vuln is its own target and step.
ci-go-static: fmt-check vet lint types-check k8s-check go-groups-check ## Go checks that need no database

# ui-build is in the gate because typecheck does not read index.html: an entry
# script pointing at a moved file passes lint, typecheck and every test. It
# runs vite alone (ui-bundle): ui-check has already type-checked everything
# `tsc -b` would, so the gate and CI do not do it twice. `make build`, `yarn
# build` and the image keep the full ui-build.
ci-web: ui-check ui-shards-check ui-e2e-shards-check ui-bundle ## Frontend half of the gate

# What CI's web-static job runs: everything but the unit tests, which run as
# shards (ui-test SHARD=i/N).
ci-web-static: ui-fmt-check ui-lint ui-typecheck ui-deadcode ui-shards-check ui-e2e-shards-check ui-bundle ## Frontend checks that are not unit tests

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

$(KUSTOMIZE):
	@echo "==> installing kustomize $(KUSTOMIZE_VERSION)"
	@GOBIN=$(@D) go install sigs.k8s.io/kustomize/kustomize/v5@$(KUSTOMIZE_VERSION)

$(KUBECONFORM):
	@echo "==> installing kubeconform $(KUBECONFORM_VERSION)"
	@GOBIN=$(@D) go install github.com/yannh/kubeconform/cmd/kubeconform@$(KUBECONFORM_VERSION)

$(HELM):
	@echo "==> installing helm $(HELM_VERSION)"
	@GOBIN=$(@D) go install helm.sh/helm/v3/cmd/helm@$(HELM_VERSION)

tools: $(GOLANGCI_LINT) $(AIR) $(GOVULNCHECK) $(GOTESTSUM) $(KUSTOMIZE) $(KUBECONFORM) $(HELM) ## Install pinned dev tools into ./.tools

print-tool-versions: ## Print the pinned tool versions
	@echo "go $(GOTOOLCHAIN)"
	@echo "golangci-lint $(GOLANGCI_LINT_VERSION)"
	@echo "air $(AIR_VERSION)"
	@echo "govulncheck $(GOVULNCHECK_VERSION)"
	@echo "gotestsum $(GOTESTSUM_VERSION)"
	@echo "kustomize $(KUSTOMIZE_VERSION)"
	@echo "kubeconform $(KUBECONFORM_VERSION)"
	@echo "helm $(HELM_VERSION)"
	@echo "kubernetes schema $(K8S_VERSION)"

# ── Kubernetes ──────────────────────────────────────
# Builds the base and the example overlay and checks every object against the
# Kubernetes schema and the CloudNativePG and Traefik CRD schemas, strictly
# (an unknown field fails). The schemas are in the repository, in
# deploy/k8s/schemas, and the check reads only those: it never goes to the
# network, and an object of a kind with no schema there fails ("could not
# find schema"). make k8s-schemas-refresh is the one place that downloads.
# The Helm chart is linted and rendered with its example settings, once for
# each kind of ingress, and checked against the same schemas. Then renders
# that must fail are run, each with the words it must fail with: helm lint
# passes with a required value missing, so helm template is the proof.
override K8S_DIRS := deploy/k8s/base deploy/k8s/overlays/example
override K8S_SCHEMAS := deploy/k8s/schemas
override HELM_CHART := deploy/helm/homedashboard
override HELM_EXAMPLE := $(HELM_CHART)/examples/values-example.yaml
override HELM_TEMPLATE = $(HELM) template homedashboard $(HELM_CHART) -n homedashboard --kube-version $(K8S_VERSION)
override K8S_SCHEMA_FLAGS := -kubernetes-version $(K8S_VERSION) \
	-schema-location '$(K8S_SCHEMAS)/kubernetes/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' \
	-schema-location '$(K8S_SCHEMAS)/crds/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'
k8s-check: $(KUSTOMIZE) $(KUBECONFORM) $(HELM) ## Build deploy/k8s and the Helm chart and check them against the schemas in the repository
	@for d in $(K8S_DIRS); do \
		echo "==> k8s-check $$d"; \
		$(KUSTOMIZE) build $$d | $(KUBECONFORM) -strict -summary -exit-on-error $(K8S_SCHEMA_FLAGS) || exit 1; \
	done
	@echo "==> k8s-check $(HELM_CHART)"
	@$(HELM) lint --strict $(HELM_CHART) -f $(HELM_EXAMPLE)
	@set -o pipefail; for kind in Ingress IngressRoute; do \
		echo "==> k8s-check $(HELM_CHART) with ingress.kind=$$kind"; \
		$(HELM_TEMPLATE) -f $(HELM_EXAMPLE) --set ingress.kind=$$kind --set backup.enabled=true --set backup.existingClaim=homedashboard-backup \
			| $(KUBECONFORM) -strict -summary -exit-on-error $(K8S_SCHEMA_FLAGS) || exit 1; \
	done
	@set -e; refused() { \
		want=$$1; shift; \
		if out=$$($(HELM_TEMPLATE) "$$@" 2>&1); then \
			echo "helm template should have failed: $$*"; exit 1; \
		fi; \
		printf '%s\n' "$$out" | grep -qF -- "$$want" || { printf 'helm template failed without "%s":\n%s\n' "$$want" "$$out"; exit 1; }; \
		echo "refused as it should be: $$want"; \
	}; \
	refused 'is required'; \
	refused 'image.tag is required' -f $(HELM_EXAMPLE) --set image.tag=; \
	refused 'image.digest is required' -f $(HELM_EXAMPLE) --set image.digest=; \
	refused 'publicUrl is required' -f $(HELM_EXAMPLE) --set publicUrl=; \
	refused 'secrets.integrations is required' -f $(HELM_EXAMPLE) --set secrets.integrations=; \
	refused 'postgres.storage.className is required' -f $(HELM_EXAMPLE) --set postgres.storage.className=; \
	refused 'networkPolicy.ingressNamespace is required' -f $(HELM_EXAMPLE) --set networkPolicy.ingressNamespace=; \
	refused 'backup.existingClaim is required' -f $(HELM_EXAMPLE) --set backup.enabled=true --set backup.existingClaim=; \
	refused 'secrets.sso is required' -f $(HELM_EXAMPLE) --set sso.enabled=true; \
	refused '/postgres/storage/size' -f $(HELM_EXAMPLE) --set postgres.storage.size=20G; \
	refused "invalid propertyName 'LOG_FORMAT'" -f $(HELM_EXAMPLE) --set extraConfig.LOG_FORMAT=text; \
	refused "invalid propertyName 'INTEGRATION_X'" -f $(HELM_EXAMPLE) --set extraConfig.INTEGRATION_X=y

# Downloads the schemas the manifests need into deploy/k8s/schemas, from the
# two commits pinned above. Run it after a change of K8S_VERSION, a pin, or a
# new kind in deploy/k8s, then commit the files. Not part of any check. Every
# variable it uses is a constant of this Makefile (override): nothing from
# outside make reaches a path or a URL here, and it removes nothing: it
# downloads into .tools and copies each file in by name. A file of a kind that
# was dropped from the lists stays until someone deletes it.
override K8S_SCHEMA_KINDS := deployment-apps-v1 networkpolicy-networking-v1 configmap-v1 namespace-v1 service-v1 cronjob-batch-v1 persistentvolumeclaim-v1 ingress-networking-v1
override K8S_SCHEMA_CRDS  := postgresql.cnpg.io/cluster_v1 traefik.io/ingressroute_v1alpha1
# Asks each registry for the manifest of every image the built manifests name
# (a HEAD request, no pull, no secret) and fails when one does not exist. It
# needs the network, so it is its own target: CI runs it, make check does not.
k8s-images-check: $(KUSTOMIZE) $(HELM) ## Check that every image deploy/k8s and the Helm chart name exists in its registry (needs the network)
	@for d in $(K8S_DIRS); do \
		echo "==> k8s-images-check $$d"; \
		$(KUSTOMIZE) build $$d | sh deploy/k8s/images-check.sh || exit 1; \
	done
	@echo "==> k8s-images-check $(HELM_CHART)"
	@set -o pipefail; $(HELM_TEMPLATE) -f $(HELM_EXAMPLE) | sh deploy/k8s/images-check.sh

k8s-schemas-refresh: ## Download the schemas deploy/k8s needs into deploy/k8s/schemas (needs the network)
	@set -e; mkdir -p $(TOOLS_DIR)/k8s-schemas-download; \
	for f in $(K8S_SCHEMA_KINDS); do \
		curl -fsS -o $(TOOLS_DIR)/k8s-schemas-download/k-$$f.json https://raw.githubusercontent.com/yannh/kubernetes-json-schema/$(K8S_SCHEMA_COMMIT)/v$(K8S_VERSION)-standalone-strict/$$f.json; \
	done; \
	for f in $(K8S_SCHEMA_CRDS); do \
		curl -fsS -o $(TOOLS_DIR)/k8s-schemas-download/c-$$(echo $$f | tr / _).json https://raw.githubusercontent.com/datreeio/CRDs-catalog/$(CRDS_CATALOG_COMMIT)/$$f.json; \
	done; \
	mkdir -p $(K8S_SCHEMAS)/kubernetes/v$(K8S_VERSION)-standalone-strict; \
	for f in $(K8S_SCHEMA_KINDS); do \
		cp -f $(TOOLS_DIR)/k8s-schemas-download/k-$$f.json $(K8S_SCHEMAS)/kubernetes/v$(K8S_VERSION)-standalone-strict/$$f.json; \
	done; \
	for f in $(K8S_SCHEMA_CRDS); do \
		mkdir -p $(K8S_SCHEMAS)/crds/$$(dirname $$f); \
		cp -f $(TOOLS_DIR)/k8s-schemas-download/c-$$(echo $$f | tr / _).json $(K8S_SCHEMAS)/crds/$$f.json; \
	done; \
	echo "==> schemas refreshed from yannh/kubernetes-json-schema@$(K8S_SCHEMA_COMMIT) and datreeio/CRDs-catalog@$(CRDS_CATALOG_COMMIT)"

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

test: $(GOTESTSUM) test-db-up ## Go tests, race + cover, on this checkout's test Postgres (make ports)
	@$(if $(TEST_P),$(if $(call is-count,$(TEST_P)),,$(error TEST_P must be empty or a whole number of 1 or more, got '$(TEST_P)')))$(GOTESTSUM) --format pkgname --format-hide-empty-pkg -- $(TEST_P_FLAG) -race -cover -count=1 $(PKGS)

# The same test target on one half of the packages, each on its own runner in CI.
test-a: ## Go tests for group A (GO_TEST_A)
	@$(MAKE) --no-print-directory test PKGS='$(GO_TEST_A)'

test-b: ## Go tests for every package not in group A or the static group
	@$(MAKE) --no-print-directory test PKGS="$$($(go-group-b) | tr '\n' ' ')"

# No test-db-up: these packages open no database, and CI runs them in the
# job that has none.
test-static: $(GOTESTSUM) ## Go tests for the static group (GO_TEST_STATIC), no database
	@$(GOTESTSUM) --format pkgname --format-hide-empty-pkg -- -race -cover -count=1 $(GO_TEST_STATIC)

go-groups-check: ## Fail unless groups A, static and B are exactly every package, each once
	@all=$$(go list $(PKGS) | sort); a=$$(go list $(GO_TEST_A) | sort); s=$$(go list $(GO_TEST_STATIC) | sort); b=$$($(go-group-b)); \
	  test -n "$$a" || { echo "!! GO_TEST_A matches no package"; exit 1; }; \
	  test -n "$$s" || { echo "!! GO_TEST_STATIC matches no package"; exit 1; }; \
	  for p in $(GO_TEST_A) $(GO_TEST_STATIC); do test -n "$$(go list $$p 2>/dev/null)" || { echo "!! GO_TEST_A or GO_TEST_STATIC names $$p, which matches no package"; exit 1; }; done; \
	  both=$$(printf '%s\n%s\n%s\n' "$$a" "$$s" "$$b" | grep -v '^$$' | sort | uniq -d); \
	  test -z "$$both" || { echo "!! in two groups: $$both"; exit 1; }; \
	  union=$$(printf '%s\n%s\n%s\n' "$$a" "$$s" "$$b" | grep -v '^$$' | sort); \
	  test "$$union" = "$$all" || { echo "!! groups A, static and B are not exactly the packages:"; diff <(echo "$$all") <(echo "$$union"); exit 1; }; \
	  echo "==> go test groups: $$(echo "$$a" | wc -l) in A, $$(echo "$$s" | wc -l) static, $$(echo "$$b" | wc -l) in B, $$(echo "$$all" | wc -l) in all"

# CI's change detection. CHANGES_BASE is the pull request's base commit and
# CHANGES_HEAD its head. The diff is from their merge base to the head (three
# dots): the pull request's own changes, the files GitHub shows, however far
# behind main the head is, with renames as a delete and an add so both sides
# count. No merge base fails. The script that decides is read from the base
# commit, never from the checkout: a pull request that edits or deletes it is
# a .github path, which the base's script sends to everything. This recipe and
# ci.yml come from the merge commit, so a pull request can still change how
# its own run decides through them: a change to either needs careful review.
# Empty CHANGES_BASE (a push, a dispatch) turns everything on. Prints
# key=value lines.
ci-changes: ## Which heavy CI jobs this change needs (CHANGES_BASE=<sha> CHANGES_HEAD=<sha>; empty means all)
	@$(if $(CHANGES_BASE),$(if $(call is-sha,$(CHANGES_BASE)),,$(error CHANGES_BASE must be a full commit sha, got '$(CHANGES_BASE)'))$(if $(call is-sha,$(CHANGES_HEAD)),,$(error CHANGES_HEAD must be a full commit sha when CHANGES_BASE is set, got '$(CHANGES_HEAD)')))if [ -z '$(CHANGES_BASE)' ]; then bash .github/ci-changes.sh --all "not a pull request"; exit $$?; fi; \
	  tmp=$$(mktemp -d); trap 'rm -r "$$tmp"' EXIT; \
	  git show '$(CHANGES_BASE):.github/ci-changes.sh' > "$$tmp/script" || { echo "!! the base $(CHANGES_BASE) has no .github/ci-changes.sh" >&2; exit 1; }; \
	  git merge-base '$(CHANGES_BASE)' '$(CHANGES_HEAD)' >/dev/null || { echo "!! $(CHANGES_BASE) and $(CHANGES_HEAD) have no merge base here" >&2; exit 1; }; \
	  git diff --no-renames --name-only -z '$(CHANGES_BASE)...$(CHANGES_HEAD)' > "$$tmp/files" || { echo "!! git diff $(CHANGES_BASE)...$(CHANGES_HEAD) failed" >&2; exit 1; }; \
	  bash "$$tmp/script" < "$$tmp/files"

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

test-db-up: ## Start this checkout's test Postgres (in memory) if it is not running, and wait for it
	@$(TEST_DB) up -d --wait --no-recreate test-db

test-db-down: ## Throw this checkout's test Postgres away (without WORKER the shared one: fails every test run in progress, in every checkout)
	@$(TEST_DB) down
	@echo "==> removed the test postgres $(TEST_DB_PROJECT)"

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

ui-test: ## vitest (SHARD=i/N runs one shard of the files, as CI does)
	@cd $(WEB_DIR) && $(YARN) test $(if $(SHARD),--shard=$(SHARD))

ui-shards-check: ## Fail unless the WEB_SHARDS shards together run every test file once
	@cd $(WEB_DIR) && all=$$($(YARN) vitest list --filesOnly | sort); \
	  test -n "$$all" || { echo "!! vitest lists no test files"; exit 1; }; \
	  on_disk=$$(find src -name '*.test.ts' -o -name '*.test.tsx' | sort); \
	  test "$$all" = "$$on_disk" || { echo "!! vitest does not run every *.test.ts(x) file:"; diff <(echo "$$on_disk") <(echo "$$all"); exit 1; }; \
	  got=$$(for i in $$(seq 1 $(WEB_SHARDS)); do $(YARN) vitest list --filesOnly --shard=$$i/$(WEB_SHARDS); done | sort); \
	  test "$$got" = "$$all" || { echo "!! the $(WEB_SHARDS) shards do not run each test file exactly once:"; diff <(echo "$$all") <(echo "$$got"); exit 1; }; \
	  echo "==> $(WEB_SHARDS) shards cover $$(echo "$$all" | wc -l) test files"

ui-e2e-browser: ## Download the chromium the browser test drives (the system libraries are the machine's)
	@cd $(WEB_DIR) && $(YARN) playwright install chromium

# Listing starts no server and no browser, so this runs in web-static. The
# files are compared first, then what playwright lists for each job against
# what it lists for all, which also catches a name that matches two files.
ui-e2e-shards-check: ## Fail unless every browser spec file is in exactly one E2E_FILES list and each test runs once
	@set -o pipefail; cd $(WEB_DIR) && disk=$$(find e2e -name '*.spec.ts' | sort) \
	    && listed=$$(printf '%s\n' $(foreach i,$(e2e-jobs),$(E2E_FILES_$(i))) | sort) || exit 1; \
	  none=$$(comm -23 <(echo "$$disk") <(echo "$$listed" | uniq)); \
	  gone=$$(comm -13 <(echo "$$disk") <(echo "$$listed" | uniq)); \
	  twice=$$(echo "$$listed" | uniq -d); \
	  test -z "$$none" || echo "!! in no browser test job (add to an E2E_FILES list in the Makefile):" $$none; \
	  test -z "$$twice" || echo "!! in two browser test jobs:" $$twice; \
	  test -z "$$gone" || echo "!! listed for a browser test job, but no such file:" $$gone; \
	  test -z "$$none$$twice$$gone" || exit 1; \
	  all=$$($(YARN) playwright test --list | grep ' › ' | sort) \
	    || { echo "!! playwright --list failed or listed no tests (a test.only is refused by forbidOnly)"; exit 1; }; \
	  dup=$$(echo "$$all" | uniq -d); test -z "$$dup" || { echo "!! two tests list the same:"; echo "$$dup"; exit 1; }; \
	  got=$$( { $(foreach i,$(e2e-jobs),test -n '$(strip $(E2E_FILES_$(i)))' \
	      && one=$$($(YARN) playwright test --list $(E2E_FILES_$(i)) | grep ' › ') && echo "$$one" \
	      || { echo "!! browser test job $(i)/$(E2E_SHARDS) lists no tests" >&2; exit 1; };) } | sort) || exit 1; \
	  test "$$got" = "$$all" || { echo "!! the $(E2E_SHARDS) browser test jobs do not run each test exactly once:"; diff <(echo "$$all") <(echo "$$got"); exit 1; }; \
	  echo "==> $(E2E_SHARDS) browser test jobs cover $$(echo "$$all" | wc -l) tests"

# Work in progress only: the tests that import what this branch changed. The
# gate and CI run the whole suite (ui-test), so this never replaces it.
ui-test-changed: ## vitest on what this branch changed against origin/main (fast, not the gate)
	@cd $(WEB_DIR) && $(YARN) vitest run --changed origin/main --passWithNoTests

ui-deadcode: ## knip: unused files, deps and exports
	@cd $(WEB_DIR) && $(YARN) deadcode

ui-check: ui-fmt-check ui-lint ui-typecheck ui-test ui-deadcode ## Every frontend check except the build

# Playwright starts bin/homedashboard itself (web/playwright.config.ts) on
# E2E_ADDR against E2E_DB, which is created empty here and dropped afterwards
# whether the tests pass or not. E2E_DB goes into SQL as an identifier, so it
# has to look like one. E2E_VERBOSE=1 shows the server's log.
#
# e2e-check, with or without WORKER, refuses an E2E_DB that is not a
# lower-case identifier, is DEV_DB, the household's database, postgres or a
# template, an E2E_ADDR that is not a host and a port (an empty one would put
# the server on 8080), and a set E2E_BASE_URL.
#
# The checks are make functions ending in $(error). They are written into the
# recipe of ui-e2e itself, and make expands a whole recipe before it runs its
# first line, so a refusal stops make before the drop is run or printed, under
# -n, -k, -j or -o e2e-guard alike. -i cannot ignore a $(error). The e2e-guard
# target runs the same checks early, so that without -j or -o a refusal comes
# before the build. No value reaches a shell before it has passed them.
e2e-check = $(strip \
  $(if $(call is-ident,$(E2E_DB)),,$(error E2E_DB must be a lower-case identifier of at most 63 characters, got '$(E2E_DB)')) \
  $(if $(call is-ident,$(E2E_DAY_DB)),,$(error E2E_DB must leave room for '_day' within 63 characters, got '$(E2E_DB)')) \
  $(if $(filter $(HOUSEHOLD_DB),$(E2E_DB)),$(error E2E_DB is the household's database '$(HOUSEHOLD_DB)', which ui-e2e would drop. Unset E2E_DB: the browser test's own is $(DEV_DB)_e2e)) \
  $(if $(filter $(DEV_DB) postgres template0 template1,$(E2E_DB)),$(error E2E_DB cannot be '$(E2E_DB)', which ui-e2e would drop. Unset E2E_DB)) \
  $(if $(filter $(HOUSEHOLD_DB),$(E2E_DAY_DB)),$(error E2E_DB's day database is the household's database '$(HOUSEHOLD_DB)', which ui-e2e would drop. Unset E2E_DB)) \
  $(if $(filter $(DEV_DB) postgres template0 template1,$(E2E_DAY_DB)),$(error E2E_DB's day database cannot be '$(E2E_DAY_DB)', which ui-e2e would drop. Unset E2E_DB)) \
  $(if $(call is-addr,$(E2E_ADDR)),,$(error E2E_ADDR must be a host and a port, like 127.0.0.1:9402, got '$(E2E_ADDR)' (empty when LISTEN_ADDR does not end in a port). Unset E2E_ADDR, see make ports)) \
  $(if $(filter 8080 5173,$(e2e-ports)),$(error E2E_ADDR puts a browser test server (its port plus 100, 200, 300 or 400) on a household port, got '$(E2E_ADDR)'. Unset E2E_ADDR, see make ports)) \
  $(if $(filter-out undefined,$(origin E2E_BASE_URL)),$(error E2E_BASE_URL is set, which would run the browser test against that server, not its own. Unset it)) \
  $(if $(SHARD),$(if $(and $(call is-shard,$(SHARD)),$(filter $(E2E_SHARDS),$(lastword $(subst /, ,$(SHARD)))),$(E2E_FILES_$(e2e-job))),,$(error SHARD must be i/N, a job and E2E_SHARDS, like 2/$(E2E_SHARDS), got '$(SHARD)'))))

e2e-guard:
	@$(e2e-check)

# E2E_BASE_URL would point the browser test at a server already running,
# which could be the household's: e2e-check refuses it, and it is removed
# from playwright's environment as well.
ui-e2e: worker-guard e2e-guard build-bundled ## Playwright against the real binary on a scratch database (needs `make db-up`; SHARD=i/N runs the files of one CI job)
	@$(worker-check)$(e2e-check)$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(E2E_DB)
	@$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(E2E_DAY_DB)
	@$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(E2E_DB)
	@$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(E2E_DAY_DB)
	@cd $(WEB_DIR) && env -u E2E_BASE_URL E2E_BIN=$(CURDIR)/bin/$(APP) E2E_DATABASE_URL='$(E2E_DATABASE_URL)' E2E_DAY_DATABASE_URL='$(E2E_DAY_DATABASE_URL)' E2E_DAY_DB=$(E2E_DAY_DB) E2E_ADDR=$(E2E_ADDR) $(YARN) test:e2e $(if $(SHARD),$(E2E_FILES_$(e2e-job))); \
	  status=$$?; cd $(CURDIR) && $(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(E2E_DB); \
	  $(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(E2E_DAY_DB); exit $$status

# A report of overlapping and cut tiles at 12 widths on every page a parent can
# open (web/scripts/layoutReport.mjs), at the layout day (LAYOUT_NOW above). It
# needs `make dev LAYOUT_DAY=yes` running on the same WORKER, and refuses a
# server on another day. It reseeds that worker's database at the layout day
# for the enroll code, then writes web/layout-report/report.json and
# report.txt. LAYOUT_PAGES=/today,/money measures those pages alone. It exits 0
# unless LAYOUT_STRICT=1.
ui-layout-report: worker-guard ## Measure overlapping and cut tiles at every width (needs make dev LAYOUT_DAY=yes, WORKER set)
	@$(if $(WORKER),,$(error make ui-layout-report needs WORKER=N: it reseeds the dev database and measures a worker's own server, never the household's))$(worker-check)$(call household-check,ui-layout-report)$(layout-pages-check)day=$$(curl -fsS http://$(LISTEN_ADDR)/api/v1/session | grep -o '"serverTime":"[0-9-]*' | cut -c15-24); \
	  test "$$day" = "$(layout-date)" || { echo "!! the server on $(LISTEN_ADDR) stands at '$$day', not the layout day $(LAYOUT_NOW). Start it with make dev LAYOUT_DAY=yes"; exit 1; }; \
	  code=$$($(DEV_LOOP_ENV) APP_ENV=dev CLOCK_FIXED=$(LAYOUT_NOW) go run ./cmd/$(APP) seed --reset --database $(DEV_DB) 2>&1 | grep -o "hde_[A-Za-z0-9_-]*" | head -1); \
	  test -n "$$code" || { echo "the seed printed no enroll code"; exit 1; }; \
	  cd $(WEB_DIR) && node scripts/layoutReport.mjs --url http://localhost:$(VITE_PORT) --code "$$code" $(if $(LAYOUT_PAGES),--pages $(LAYOUT_PAGES)) $(if $(LAYOUT_STRICT),--strict)

layout-date = $(firstword $(subst T, ,$(LAYOUT_NOW)))
layout-pages-check = $(if $(LAYOUT_PAGES),$(if $(call is-pages,$(LAYOUT_PAGES)),,$(error LAYOUT_PAGES must be paths joined by commas like /today$(comma)/money: got '$(LAYOUT_PAGES)')))

ui-build: ## Build the frontend into the Go embed directory (type check, then bundle)
	@cd $(WEB_DIR) && $(YARN) build
	@$(MAKE) --no-print-directory webui-check

ui-bundle: ## Bundle the frontend without the type check (the gate has just run it)
	@cd $(WEB_DIR) && $(YARN) vite build
	@$(MAKE) --no-print-directory webui-check

# Refuses a bundle that is the placeholder alone, or whose shell references
# assets relatively: served from /admin/people that resolves to
# /admin/assets/..., gets the shell back as text/html, and the page is blank
# while answering 200.
#
# The entry script must end with the whole mark (web/src/lib/wholeMark.ts),
# which a build plugin adds (web/vite.config.ts). Without it every wall loads
# itself again on each load and no wall ever updates itself, and every test
# still passes: so the built file itself is read here.
webui-check: ## Refuse a placeholder-only or relatively-referenced bundle, or an entry without its whole mark
	@test -f $(WEBUI_DIR)/index.html || { echo "!! $(WEBUI_DIR) holds only the placeholder; run 'make ui-build'"; exit 1; }
	@grep -q '"/assets/' $(WEBUI_DIR)/index.html || { echo "!! index.html has no absolute /assets/ reference; vite base must stay '/'"; exit 1; }
	@test -f $(WEBUI_DIR)/.keep || { echo "!! $(WEBUI_DIR)/.keep is missing; web/public/.keep must exist"; exit 1; }
	@entry=$$(grep -o '<script type="module"[^>]*src="/assets/[^"]*\.js"' $(WEBUI_DIR)/index.html | grep -o 'assets/[^"]*\.js' | head -n 1); \
	  test -n "$$entry" || { echo "!! index.html names no module script under /assets/"; exit 1; }; \
	  tail -c 200 "$(WEBUI_DIR)/$$entry" | tr -d '\n' | grep -q 'setAttribute("data-whole","");$$' || { echo "!! $$entry does not end with the whole mark (web/src/lib/wholeMark.ts)"; exit 1; }

# ── Build ───────────────────────────────────────────
GO_BUILD = CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/ ./cmd/...

build: ui-build ## Build bin/homedashboard and bin/homedashboard-migrate (frontend embedded)
	$(GO_BUILD)

# What the browser test runs: the same binary without the type check, which
# the gate (web-static, ui-check) runs on every change, so each e2e shard
# does not run it again.
build-bundled: ui-bundle ## build, without the frontend type check
	$(GO_BUILD)

build-linux: ui-build ## Cross-build linux/amd64 into bin/linux-amd64/
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/linux-amd64/ ./cmd/...

# The deploy stack, built from this checkout and driven end to end over HTTP
# (internal/composesmoke): up with the staging overlay, first-boot setup code,
# a claimed second device, YNAB and Google through the stand-ins, a restart,
# down -v. It needs Docker, is not in `make check` and runs in CI as its own
# job.
#
# It runs under a project of its own and on ports the kernel gives it. The
# guard below refuses, with or without WORKER, a SMOKE_PROJECT that does not
# start with homedashboard-smoke- (so never the deploy stack's
# homedashboard-deploy, the dev database's homedashboard or the test
# database's homedashboard-test) or has anything but lower-case letters,
# digits and hyphens, and a SMOKE_PORT or SMOKE_MOCK_PORT that is not a port,
# is one of the stacks' own (8080, 8501, 5173, 5432, 5450, 8590) or is the
# other's. COMPOSE_PROJECT_NAME from outside is dropped: the test names the
# project itself with -p. Left empty, the project is homedashboard-smoke- and
# a random suffix, and the ports are free ones.
#
# The checks are make functions ending in $(error), written into the recipe
# of compose-smoke itself, so -n, -k, -j and -o cannot run the command
# without them. smoke-guard runs them early.
SMOKE_PROJECT   ?=
SMOKE_PORT      ?=
SMOKE_MOCK_PORT ?=
override SMOKE_PROJECT   := $(SMOKE_PROJECT)
override SMOKE_PORT      := $(SMOKE_PORT)
override SMOKE_MOCK_PORT := $(SMOKE_MOCK_PORT)
override SMOKE_OWN_PORTS := 8080 8501 5173 5432 5450 8590
smoke-check = $(strip \
  $(if $(SMOKE_PROJECT),$(if $(and $(call exact,$(SMOKE_PROJECT)),$(filter homedashboard-smoke-%,$(SMOKE_PROJECT)),$(if $(call drop-chars,$(SMOKE_PROJECT),$(LOWER) $(DIGITS) -),,yes),$(if $(word 41,$(call spread,$(SMOKE_PROJECT),$(LOWER) $(DIGITS) -)),,yes)),,$(error SMOKE_PROJECT must start with homedashboard-smoke- and hold only lower-case letters, digits and hyphens (at most 40 characters), got '$(SMOKE_PROJECT)'. It is never the deploy stack's name. Unset it for a random one))) \
  $(if $(SMOKE_PORT),$(if $(call is-port,$(SMOKE_PORT)),,$(error SMOKE_PORT is not a port number, got '$(SMOKE_PORT)'. Unset it for a free one))) \
  $(if $(SMOKE_MOCK_PORT),$(if $(call is-port,$(SMOKE_MOCK_PORT)),,$(error SMOKE_MOCK_PORT is not a port number, got '$(SMOKE_MOCK_PORT)'. Unset it for a free one))) \
  $(if $(filter $(SMOKE_OWN_PORTS),$(SMOKE_PORT) $(SMOKE_MOCK_PORT)),$(error SMOKE_PORT and SMOKE_MOCK_PORT cannot be one of $(SMOKE_OWN_PORTS), which other stacks use. Unset them for free ports)) \
  $(if $(and $(SMOKE_PORT),$(filter $(SMOKE_PORT),$(SMOKE_MOCK_PORT))),$(error SMOKE_PORT and SMOKE_MOCK_PORT are the same port)))

smoke-guard:
	@$(smoke-check)

compose-smoke: smoke-guard ## The deploy stack end to end: first boot, claim, connect, restart (needs Docker; own project and free ports)
	@$(smoke-check)env -u COMPOSE_PROJECT_NAME -u COMPOSE_FILE COMPOSE_SMOKE_PROJECT='$(SMOKE_PROJECT)' COMPOSE_SMOKE_PORT='$(SMOKE_PORT)' COMPOSE_SMOKE_MOCK_PORT='$(SMOKE_MOCK_PORT)' \
	  go test -tags composesmoke -count=1 -timeout 15m -v ./internal/composesmoke/

# The https front door on a real Docker: a decoy network on 172.31.0.0/16,
# the plain stack beside it, then compose.https.yml and its proofs. For CI:
# it binds 80, 443 and 8080 on the host.
compose-https-proof: ## The https overlay beside a decoy network, then its proofs (CI only; binds 80, 443, 8080)
	$(if $(filter true,$(CI)),,$(error compose-https-proof runs only in CI (CI=true): it builds images and binds 80, 443 and 8080, which on a household's box are the household's))env -u COMPOSE_PROJECT_NAME -u COMPOSE_FILE bash .github/compose-https-proof.sh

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
ports: ## This checkout's dev database, ports and test server
	@echo "checkout     $(CHECKOUT)$(if $(IS_MAIN), (main),)"
	@echo "WORKER       $(or $(WORKER),(none))"
	@echo "DEV_DB       $(DEV_DB)"
	@echo "LISTEN_ADDR  $(LISTEN_ADDR)"
	@echo "VITE_PORT    $(VITE_PORT)   (open http://localhost:$(VITE_PORT) under make dev)"
	@echo "E2E          $(E2E_DB) on $(E2E_ADDR)$(if $(E2E_ADDR),  (evening server on +100))"
	@echo "MOCK_ADDR    $(MOCK_ADDR)   (make mock)"
	@echo "TEST_DB      project $(TEST_DB_PROJECT) on 127.0.0.1:$(TEST_DB_PORT), cluster_name $(TEST_DB_CLUSTER)$(if $(WORKER),, (shared))"

# A worker must never reach the household. With WORKER set, worker-check
# refuses a DEV_DB that is not a lower-case identifier or is the household's
# database, postgres or a template; a LISTEN_ADDR that is not a host and a
# port, or is on 8080; a VITE_PORT that is not a port number, or is 5173; an
# E2E_ADDR on 8080 or 5173; and a DB_PORT that is not a port number. The
# server and Vite fall back to 8080 and 5173 when theirs is unusable. A port
# with a leading zero is refused. DATABASE_URL is always built from DEV_DB
# (above), so this covers it. Without WORKER it does nothing.
#
# As with e2e-check, it is a make function ending in $(error), written into
# the recipe of every target that uses these values, so -n, -k, -j, -i and
# -o worker-guard cannot run the command without it. worker-guard runs it
# early, so that without -j or -o a refusal comes before anything is started.
override worker-check = $(if $(WORKER),$(strip \
  $(if $(call is-ident,$(DEV_DB)),,$(error WORKER=$(WORKER) but DEV_DB is not a lower-case identifier of at most 63 characters, got '$(DEV_DB)'. Unset DEV_DB: the worker's own is $(APP)_w$(WORKER))) \
  $(if $(filter $(HOUSEHOLD_DB),$(DEV_DB)),$(error WORKER=$(WORKER) but DEV_DB is the household's database '$(HOUSEHOLD_DB)'. Unset DEV_DB: the worker's own is $(APP)_w$(WORKER))) \
  $(if $(filter postgres template0 template1,$(DEV_DB)),$(error WORKER=$(WORKER) but DEV_DB cannot be '$(DEV_DB)'. Unset DEV_DB: the worker's own is $(APP)_w$(WORKER))) \
  $(if $(call is-port,$(DB_PORT)),,$(error WORKER=$(WORKER) but DB_PORT is not a port number, got '$(DB_PORT)'. Unset DB_PORT)) \
  $(if $(call is-addr,$(LISTEN_ADDR)),,$(error WORKER=$(WORKER) but LISTEN_ADDR is not a host and a port, got '$(LISTEN_ADDR)'. Unset LISTEN_ADDR, see make ports)) \
  $(if $(filter 8080,$(call port-of,$(LISTEN_ADDR))),$(error WORKER=$(WORKER) but LISTEN_ADDR is on 8080, the household's port. Unset LISTEN_ADDR, see make ports)) \
  $(if $(call is-port,$(VITE_PORT)),,$(error WORKER=$(WORKER) but VITE_PORT is not a port number, got '$(VITE_PORT)'. Unset VITE_PORT, see make ports)) \
  $(if $(filter 5173,$(VITE_PORT)),$(error WORKER=$(WORKER) but VITE_PORT is 5173, the household's port. Unset VITE_PORT, see make ports)) \
  $(if $(E2E_ADDR),$(if $(call is-addr,$(E2E_ADDR)),,$(error WORKER=$(WORKER) but E2E_ADDR is not a host and a port, got '$(E2E_ADDR)'. Unset E2E_ADDR, see make ports))) \
  $(if $(filter 8080 5173,$(call port-of,$(E2E_ADDR))),$(error WORKER=$(WORKER) but E2E_ADDR is on a household port. Unset E2E_ADDR, see make ports))))

worker-guard:
	@$(worker-check)

# Without WORKER, the three targets that destroy or roll back data (db-recreate,
# migrate-down and seed with --reset) refuse the household's database: DEV_DB
# equal to HOUSEHOLD_DB (the main checkout, or DEV_DB=homedashboard), and a
# DATABASE_URL from outside make, which migrate-down and seed (and the migrate
# at the end of db-recreate) connect to instead of DEV_DB. With WORKER set
# worker-check already covers both, since DATABASE_URL is rebuilt from DEV_DB.
# The one way through is HOUSEHOLD_OK=yes on the command line, never the
# environment: `make migrate-down HOUSEHOLD_OK=yes`.
# Like worker-check it is a make function written into each recipe, so -n, -k,
# -j and -o cannot run the command without it.
# This guard is there to catch accidents, not someone set on getting round it.
# MAKEFLAGS=HOUSEHOLD_OK=yes or GNUMAKEFLAGS=HOUSEHOLD_OK=yes in the environment
# would give HOUSEHOLD_OK the origin "command line", and other things the
# environment can hand make (a variable of any name, an --eval, MAKEFILES) can
# switch the check off the same way. So household-check refuses a guarded
# target when make's starting environment has: a word with = or a backslash in
# it, a --, an --eval or -E, or the environment-overrides flag (-e, also inside
# a bundle like -ke, or as the first word without a dash) in MAKEFLAGS or
# GNUMAKEFLAGS, or a non-empty MAKEFILES. Plain flags such as -k or -j4 are
# fine. Any short-flag word containing e or E is refused, which is more than
# needed and on purpose. An eval or MAKEFILES runs before this file is read, so
# every function the guard uses is defined with override: nothing from the
# environment, an eval or a makefile can redefine it. It reads that environment from /proc (Linux
# only; without /proc this refusal does not fire), because newer make versions
# export command-line variables back to $(shell) as MAKEFLAGS.
# It does not look at MAKELEVEL, which the environment can set too. No sub-make
# runs a guarded target, so none needs an inherited opt-in.
override household-env-pattern = ^(GNU)?MAKEFLAGS=[[:space:]]*[^-=\\[:space:]]*[eE]|^(GNU)?MAKEFLAGS=([^[:space:]]*[[:space:]]+)*(--|[^[:space:]]*[=\\][^[:space:]]*|-[^-[:space:]]*[eE][^[:space:]]*|--e[^[:space:]]*)([[:space:]].*)?$$|^MAKEFILES=.
# The read runs once, at parse time, in /bin/sh with fixed flags and an absolute
# grep: bash's startup file and function variables, make's shell flags and PATH
# in the environment cannot make it report nothing, and grep runs with LC_ALL=C
# so the locale in the environment cannot make the pattern miss. SHELL goes back
# to bash straight after.
override SHELL := /bin/sh
override .SHELLFLAGS := -c
override household-in-env := $(strip $(shell LC_ALL=C /usr/bin/grep -azqE '$(household-env-pattern)' /proc/$$PPID/environ 2>/dev/null && echo yes))
override SHELL := /bin/bash
override household-check = $(if $(household-in-env),$(error The environment sets make up to skip this check: MAKEFLAGS or GNUMAKEFLAGS has a variable assignment, --, an eval, the environment-overrides flag or a backslash, or MAKEFILES is set. Unset it: the opt-in is HOUSEHOLD_OK=yes on the make command line only))$(if $(or $(WORKER),$(and $(findstring command line,$(origin HOUSEHOLD_OK)),$(filter yes,$(HOUSEHOLD_OK)))),,$(strip \
  $(if $(filter $(HOUSEHOLD_DB),$(DEV_DB)),$(error make $(1) refuses the household's database '$(HOUSEHOLD_DB)'. Use a worktree's own DEV_DB or WORKER=N; the owner can pass HOUSEHOLD_OK=yes on the command line)) \
  $(if $(filter-out file,$(origin DATABASE_URL)),$(error make $(1) refuses a DATABASE_URL from outside make, from the $(origin DATABASE_URL): migrate-down and seed connect to it, not to DEV_DB. Unset it, or the owner can pass HOUSEHOLD_OK=yes on the command line))))
# The layout day stops a clock, so it is a worker's alone: LAYOUT_DAY=yes
# without WORKER refuses, and the household's server never runs on a fixed day.
# DEV_NOW is the same, and one of the two is enough.
override dev-now-check = $(if $(DEV_NOW),$(if $(WORKER),,$(error make $(1) DEV_NOW needs WORKER=N: a named day stops a worker's own clock, never the household's))$(if $(LAYOUT_DAY),$(error make $(1) takes DEV_NOW or LAYOUT_DAY=yes, not both))$(if $(dev-now),,$(error make $(1) DEV_NOW must be a real date and time like 2027-01-03T09:00)))
override layout-day-check = $(call dev-now-check,$(1))$(if $(LAYOUT_DAY),$(if $(WORKER),,$(error make $(1) LAYOUT_DAY=yes needs WORKER=N: the layout day stops a worker's own clock, never the household's)))
override seed-database = $(if $(findstring reset,$(SEED_ARGS)),$(if $(findstring database,$(SEED_ARGS)),, --database $(DEV_DB)))
override seed-check = $(if $(findstring reset,$(SEED_ARGS)),$(call household-check,seed with --reset))

# The dev Postgres is one container every checkout and worker shares, so a
# worker never stops or resets it: with WORKER set, db-down and db-reset
# refuse. Without WORKER they do what they always did. The refusal line
# carries `+` so `make -n` shows it; DB_PORT and DEV_DB reach it only as
# environment variables, so the shell never runs any part of them.
shared-dev-db-refusal = echo "!! WORKER=$(WORKER): make $(1) would $(2) the dev Postgres on $$DB_PORT, which every checkout and worker shares. A worker does not. For a fresh database of your own use make db-recreate (drops and recreates $$GUARD_DEV_DB only, then migrates)"; exit 1
db-down db-reset: export GUARD_DEV_DB = $(DEV_DB)

dev: worker-guard $(AIR) db-up db-create migrate ## Go (air) on LISTEN_ADDR + Vite on VITE_PORT, hot reload; Ctrl-C stops both
	@$(worker-check)$(call layout-day-check,dev)$(mock-addr-check)$(call port-free,$(LISTEN_PORT),LISTEN_ADDR)
	@$(call port-free,$(VITE_PORT),VITE_PORT)
	@trap 'kill 0' INT TERM EXIT; \
	  $(DEV_LOOP_ENV) $(AIR) & \
	  (cd $(WEB_DIR) && $(DEV_VITE_ENV) $(YARN) dev) & \
	  wait

dev-backend: worker-guard $(AIR) db-up db-create migrate ## Just the Go server under air, on LISTEN_ADDR
	@$(worker-check)$(call layout-day-check,dev-backend)$(mock-addr-check)$(call port-free,$(LISTEN_PORT),LISTEN_ADDR)
	@$(DEV_LOOP_ENV) $(AIR)

dev-frontend: worker-guard ## Just the Vite dev server on VITE_PORT, proxying /api/v1 to LISTEN_ADDR
	@$(worker-check)$(call port-free,$(VITE_PORT),VITE_PORT)
	@cd $(WEB_DIR) && $(DEV_VITE_ENV) $(YARN) dev

run: worker-guard ## Run the server once against the dev database, on LISTEN_ADDR
	@$(worker-check)$(call layout-day-check,run)$(mock-addr-check)$(call port-free,$(LISTEN_PORT),LISTEN_ADDR)
	$(DEV_SERVER_ENV) go run ./cmd/$(APP)

# api-walk reads every GET route of a running sample home and fails on a 5xx.
# The screen's sign-in is the storage-state file WALK_STATE names (as team
# preview --browser writes it); WALK_PERSON and WALK_PIN make its one POST,
# the parent's PIN sign-in. They reach the walker through the environment and
# are never printed. The walker refuses every other write and prints routes
# and statuses only. It refuses the household's server on 8080 unless the
# owner passes HOUSEHOLD_OK=yes on the command line.
override api-walk-check = $(if $(call is-addr,$(LISTEN_ADDR)),,$(error LISTEN_ADDR must be a host and a port, got '$(LISTEN_ADDR)'. Unset it, see make ports))$(if $(household-in-env),$(error The environment sets make up to skip this check: MAKEFLAGS or GNUMAKEFLAGS has a variable assignment, --, an eval, the environment-overrides flag or a backslash, or MAKEFILES is set. Unset it: the opt-in is HOUSEHOLD_OK=yes on the make command line only))$(if $(filter 8080,$(LISTEN_PORT)),$(if $(and $(findstring command line,$(origin HOUSEHOLD_OK)),$(filter yes,$(HOUSEHOLD_OK))),,$(error make api-walk refuses the household's server on 8080: it is for a seeded sample home. Use WORKER=N; the owner can pass HOUSEHOLD_OK=yes on the command line)))$(foreach v,WALK_STATE WALK_PERSON WALK_PIN,$(if $(strip $($(v))),,$(error make api-walk needs $(v) set)))

api-walk: worker-guard ## Walk every GET route of a running seeded sample home (WALK_STATE, WALK_PERSON, WALK_PIN)
	@$(worker-check)$(api-walk-check)go run ./cmd/homedashboard-walk -base http://$(LISTEN_ADDR)

# SEED_ARGS passes flags through: make seed SEED_ARGS="--reset --theme everyday"
# A reset names the database it empties: make adds --database $(DEV_DB) unless
# SEED_ARGS names one, and the seed refuses a name that is not the database it
# is connected to.
# The enroll link it prints is for `make dev` (DEV_PUBLIC_URL). For `make run`,
# open the same link on LISTEN_ADDR instead: the token after the # is the same.
seed: worker-guard ## Fill the dev database with the sample family (SEED_ARGS="--reset")
	@$(worker-check)$(call layout-day-check,seed)$(seed-check)$(DEV_LOOP_ENV) go run ./cmd/$(APP) seed $(SEED_ARGS)$(seed-database)

# ── Database ────────────────────────────────────────
# One Postgres container serves every checkout's dev database. db-down and
# db-reset take it away from all of them at once, so a worker cannot run them;
# db-create and db-recreate touch DEV_DB only. The tests are never on it.
db-up: ## Start the dev Postgres and wait for it
	@docker compose up -d --wait db
	@echo "==> postgres ready on 127.0.0.1:$(DB_PORT)"

db-down: ## Stop Postgres, keep its data (stops it for every checkout; refused with WORKER)
ifneq ($(WORKER),)
	+@$(call shared-dev-db-refusal,db-down,stop)
else
	@docker compose down
endif

db-reset: ## Stop Postgres and delete its volume (every checkout's databases; refused with WORKER)
ifneq ($(WORKER),)
	+@$(call shared-dev-db-refusal,db-reset,stop and delete every database on)
else
	@docker compose down -v
endif

# DEV_DB goes into SQL as an identifier, so it has to look like one. Like the
# guards, the check is a make function, written into the recipes that use
# DEV_DB as well, so no value reaches a shell before it has passed.
dev-db-check = $(strip \
  $(if $(call is-ident,$(DEV_DB)),,$(error DEV_DB must be a lower-case identifier of at most 63 characters, got '$(DEV_DB)')) \
  $(if $(filter postgres template0 template1,$(DEV_DB)),$(error DEV_DB cannot be '$(DEV_DB)')))

dev-db-name-check: worker-guard
	@$(dev-db-check)

db-create: worker-guard dev-db-name-check ## Create the DEV_DB database when it is missing
	@$(worker-check)$(dev-db-check)if [ "$$($(DB_ADMIN) psql -U $(APP) -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname = '$(DEV_DB)'")" = 1 ]; then \
		echo "==> database $(DEV_DB) exists"; \
	else \
		$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(DEV_DB) && echo "==> created database $(DEV_DB)"; \
	fi

db-recreate: worker-guard dev-db-name-check ## Drop and recreate DEV_DB only, then migrate it
	@$(worker-check)$(call household-check,db-recreate)$(dev-db-check)$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(DEV_DB)
	@$(DB_ADMIN) createdb -U $(APP) -O $(APP) $(DEV_DB)
	@echo "==> recreated database $(DEV_DB)"
	@$(MAKE) --no-print-directory migrate

migrate: worker-guard ## Apply pending migrations to DEV_DB
	@$(worker-check)go run ./cmd/$(APP)-migrate up

migrate-down: worker-guard ## Roll back one migration on DEV_DB
	@$(worker-check)$(call household-check,migrate-down)go run ./cmd/$(APP)-migrate down

migrate-status: worker-guard ## List migrations on DEV_DB
	@$(worker-check)go run ./cmd/$(APP)-migrate status

db-list: ## Every database on the dev Postgres, with its size
	@$(DB_ADMIN) psql -U $(APP) -d postgres -c "SELECT datname AS database, pg_size_pretty(pg_database_size(datname)) AS size FROM pg_database WHERE NOT datistemplate AND datname <> 'postgres' ORDER BY datname"

# The household's own database is never dropped from here: db-reset is the
# one way to lose it, and it says so.
db-drop-check = $(strip \
  $(if $(call is-ident,$(DB)),,$(error say which: make db-drop DB=<name>, see make db-list)) \
  $(if $(filter $(HOUSEHOLD_DB) $(APP) postgres template0 template1,$(DB)),$(error $(DB) is not dropped from here)))

db-drop: ## Drop one database from the dev Postgres: make db-drop DB=homedashboard_goals_p3_4
	@$(db-drop-check)$(DB_ADMIN) dropdb -U $(APP) --if-exists --force $(DB)
	@echo "==> dropped database $(DB)"

psql: worker-guard ## Shell on DEV_DB
	@$(worker-check)docker compose exec db psql -U $(APP) -d $(DEV_DB)

# ── Project ─────────────────────────────────────────
clean: ## Remove build output
	rm -rf bin tmp coverage.out
	find $(WEBUI_DIR) -mindepth 1 ! -name .keep -exec rm -rf {} +

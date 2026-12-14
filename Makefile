# mab-go/.github: the organization's profile. Run 'make' to list the commands, and
# make setup once, to install the pinned tools into bin/.
#
# Every go command here runs on the Go that go.mod names. Go fetches that toolchain if
# it isn't installed.

GO_VERSION := 1.26.11
export GOTOOLCHAIN := go$(GO_VERSION)

GOLANGCI_LINT_VERSION ?= v2.11.3

BIN := bin
GOLANGCI := $(BIN)/golangci-lint

.DEFAULT_GOAL := help

.PHONY: help setup fetch profile waiting check test vet lint fmt\:check profile\:check

help: ## List the commands
	@grep -E '^([a-zA-Z_-]|\\:)+:.*## ' $(MAKEFILE_LIST) | sed -E 's/^(([a-zA-Z_-]|\\:)+):[^#]*## /\1\t/; s/\\:/:/g' | expand -t 16

setup: ## Install golangci-lint into bin/, built with the Go that go.mod names
	GOBIN=$(abspath $(BIN)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

fetch: ## Bring profile/register.json up to date from GitHub (GITHUB_TOKEN, if set, raises the rate limit)
	go run ./cmd/fetch -file profile/register.json

profile: ## Rewrite the README's register from profile/register.json
	go run ./cmd/profile -dir profile

waiting: ## Fail if a repository in profile/register.json waits for its line on what it is for
	go run ./cmd/profile -dir profile -waiting

check: fmt\:check vet lint test profile\:check ## Run every check, as CI does

test: ## Run the tests
	go test ./...

vet: ## Run go vet
	go vet ./...

lint: ## Lint with .golangci.yml
	@test -x $(GOLANGCI) || (echo "Run 'make setup' to install golangci-lint" && exit 1)
	$(GOLANGCI) run ./...

fmt\:check: ## Fail if any Go file isn't formatted
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w ."; exit 1; }

profile\:check: ## Fail if the README's register differs from what profile/register.json holds
	go run ./cmd/profile -dir profile -check

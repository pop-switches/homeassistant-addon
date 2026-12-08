SHELL := /bin/bash -e

GOIMPORTS_VERSION := v0.38.0
MOCKERY_VERSION := v3.9.2

# Vet, then format with goimports (rewrites files in place)
lint:
	CGO_ENABLED=0 go vet ./...
	go run golang.org/x/tools/cmd/goimports@$(GOIMPORTS_VERSION) -w .
.PHONY: lint

# Regenerate code (mocks for every exported interface, see .mockery.yml)
generate:
	go run github.com/vektra/mockery/v3@$(MOCKERY_VERSION)
.PHONY: generate

# Run the unit tests
unit-test:
	go test -race -count=1 ./...
.PHONY: unit-test

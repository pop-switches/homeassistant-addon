SHELL := /bin/bash -e

MF_PATH := $(dir $(realpath $(lastword $(MAKEFILE_LIST))))
ADDON_ROOT := $(MF_PATH)/smart-switches

IMAGE_NAME := ha-smart-switches

tidy-server:
	@cd $(ADDON_ROOT)/server; \
	go mod tidy; \
	go fmt ./...
.PHONY: tidy-server

lint-server:
	@$(MAKE) -C $(ADDON_ROOT)/server lint
.PHONY: lint-server

test-server:
	@$(MAKE) -C $(ADDON_ROOT)/server unit-test
.PHONY: test-server

generate-mocks:
	@$(MAKE) -C $(ADDON_ROOT)/server generate
.PHONY: generate-mocks

build-server:
	@cd $(ADDON_ROOT); \
	\
	IMAGE_NAME=$(IMAGE_NAME) \
		bash scripts/build-server.sh
.PHONY: build-server

run-server: build-server
	@cd $(ADDON_ROOT)/local; \
	\
	IMAGE_NAME=$(IMAGE_NAME) \
		bash ../scripts/run-server.sh
.PHONY: run-server

# Run mockha, the server and the site natively (no Docker); Ctrl-C stops all
dev:
	@bash $(ADDON_ROOT)/scripts/dev.sh
.PHONY: dev

generate-server-spec:
	@cd $(ADDON_ROOT)/server; \
	rm -rf spec; \
	mkdir spec; \
	\
	go run . get-openapi \
		| yq -P -I2 -o=yaml '.' \
		> spec/openapi.yaml; \
	\
	git status -s -- spec
.PHONY: generate-server-spec

generate-server-sdk:
	@docker run --rm \
		--user $$(id -u) \
		-v $(ADDON_ROOT)/site/src/api:/local \
		-v $(ADDON_ROOT)/server/spec:/spec \
		openapitools/openapi-generator-cli:latest generate \
		-i /spec/openapi.yaml \
		-g typescript \
		-o /local/ \
		--additional-properties="npmName=@smart-switches/server,npmVersion=0.0.0,paramNaming=original,modelPropertyNaming=original"
	@# The site imports the sdk's TypeScript directly and never uses its compiled
	@# dist/, so drop the generated "prepare" script. Otherwise `npm ci` compiles
	@# the sdk with tsc, which forces the Docker site install layer to copy the
	@# sdk sources and breaks its caching.
	@jq 'del(.scripts.prepare)' $(ADDON_ROOT)/site/src/api/package.json \
		> $(ADDON_ROOT)/site/src/api/package.json.tmp \
		&& mv $(ADDON_ROOT)/site/src/api/package.json.tmp $(ADDON_ROOT)/site/src/api/package.json
.PHONY: generate-server-sdk

install-site:
	@TARGET_VERSION=$$(cat $(ADDON_ROOT)/site/.nvmrc); \
	\
	if [[ -z "$$TARGET_VERSION" ]]; then \
		echo "ERROR: .nvmrc file is missing or empty" >&2; \
		exit 1; \
	fi; \
	\
	if [[ -n "$$NVM_DIR" ]]; then \
		. "/usr/local/opt/nvm/nvm.sh"; \
		nvm install "$$TARGET_VERSION"; \
	fi; \
	\
	cd $(ADDON_ROOT)/site; \
	npm ci
.PHONY: install-site

build-site: install-site
	@cd $(ADDON_ROOT)/site && npm run build
.PHONY: build-site

run-site: install-site
	@cd $(ADDON_ROOT)/site && npm run develop
.PHONY: run-site

build-mockha:
	@cd $(ADDON_ROOT)/mockha; \
	\
	GOOS=linux go build \
		-tags netgo \
		-o mockha-linux; \
	\
	DOCKER_BUILDKIT=1 docker build --quiet --tag lucaspopp0/mockha:latest .
.PHONY: build-mockha

run-mockha:
	@make build-mockha; \
	\
	docker run --rm -p 8123:8123 lucaspopp0/mockha:latest
.PHONY: run-mockha

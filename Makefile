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

# The spec and SDK are not committed: the image build generates them itself
# (see smart-switches/Dockerfile). These targets are for local development.
generate-server-spec:
	@cd $(ADDON_ROOT)/server; \
	rm -rf spec; \
	mkdir spec; \
	\
	go run . get-openapi > spec/openapi.json
.PHONY: generate-server-spec

# Keep the generator version and flags in sync with the Dockerfile
generate-server-sdk: generate-server-spec
	@mkdir -p $(ADDON_ROOT)/site/src/api; \
	\
	docker run --rm \
		--user $$(id -u) \
		-v $(ADDON_ROOT)/site/src/api:/local \
		-v $(ADDON_ROOT)/server/spec:/spec \
		openapitools/openapi-generator-cli:v7.28.0 generate \
		-i /spec/openapi.json \
		-g typescript \
		-o /local/ \
		--additional-properties="npmName=@smart-switches/server,npmVersion=0.0.0,paramNaming=original,modelPropertyNaming=original"
.PHONY: generate-server-sdk

# Generated on first use; run generate-server-sdk again after changing the API
$(ADDON_ROOT)/site/src/api/index.ts:
	@$(MAKE) generate-server-sdk

build-site: $(ADDON_ROOT)/site/src/api/index.ts
	@cd $(ADDON_ROOT)/site && npm run build
.PHONY: build-site

run-site: $(ADDON_ROOT)/site/src/api/index.ts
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

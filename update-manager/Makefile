MF_PATH := $(dir $(realpath $(lastword $(MAKEFILE_LIST))))

IMAGE_NAME := hass-update-manager
MOCKERY_VERSION := v3.9.2

tidy-server:
	@cd $(MF_PATH)/server; \
	go mod tidy
.PHONY: tidy-server

lint-server:
	@cd $(MF_PATH)/server; \
	CGO_ENABLED=0 go vet ./...; \
	go run golang.org/x/tools/cmd/goimports@v0.38.0 -w .
.PHONY: lint-server

generate-mocks:
	@cd $(MF_PATH)/server; \
	go run github.com/vektra/mockery/v3@$(MOCKERY_VERSION)
.PHONY: generate-mocks

test-server:
	@cd $(MF_PATH)/server; \
	go test -race -count=1 ./...
.PHONY: test-server

build-server:
	@cd $(MF_PATH); \
	\
	IMAGE_NAME=$(IMAGE_NAME) \
		bash scripts/build-server.sh
.PHONY: local-build

run-server: build-server
	@cd $(MF_PATH)/local; \
	\
	IMAGE_NAME=$(IMAGE_NAME) \
		bash ../scripts/run-server.sh
.PHONY: local-run

generate-server-spec:
	@set -e; \
	\
	cd server; \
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
		-v $(MF_PATH)/site/src/api:/local \
		-v $(MF_PATH)/server/spec:/spec \
		openapitools/openapi-generator-cli:v7.28.0 generate \
		-i /spec/openapi.yaml \
		-g typescript \
		-o /local/ \
		--additional-properties="npmName=@update-manager/server,npmVersion=0.0.0,paramNaming=original,modelPropertyNaming=original"
	@# The site imports the sdk's TypeScript directly and never uses its compiled
	@# dist/, so drop the generated "prepare" script. Otherwise `npm ci` compiles
	@# the sdk with tsc, which forces the Docker site install layer to copy the
	@# sdk sources and breaks its caching.
	@jq 'del(.scripts.prepare)' $(MF_PATH)/site/src/api/package.json \
		> $(MF_PATH)/site/src/api/package.json.tmp \
		&& mv $(MF_PATH)/site/src/api/package.json.tmp $(MF_PATH)/site/src/api/package.json
.PHONY: generate-server-sdk


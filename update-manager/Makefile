MF_PATH := $(dir $(realpath $(lastword $(MAKEFILE_LIST))))

IMAGE_NAME := hass-update-manager

tidy-server:
	@cd $(MF_PATH)/server; \
	go mod tidy
.PHONY: tidy-server

lint-server:
	@cd $(MF_PATH)/server; \
	CGO_ENABLED=0 go vet ./...; \
	go run golang.org/x/tools/cmd/goimports@v0.38.0 -w .
.PHONY: lint-server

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


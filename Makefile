.DEFAULT_GOAL := build
VERSION := $(shell tr -d '\r\n' < version.txt)
CHART_VERSION := $(shell sed -n 's/^version: //p' charts/kubepqc/Chart.yaml)
CHART_APP_VERSION := $(shell sed -n 's/^appVersion: "\(.*\)"/\1/p' charts/kubepqc/Chart.yaml)
CHART_README_VERSION := $(shell sed -n 's/.*release-version: \([^ ]*\).*/\1/p' charts/kubepqc/README.md)
README_VERSION := $(shell sed -n 's/.*release-version: \([^ ]*\).*/\1/p' README.md)

.PHONY: build check-version package test vet helm-lint web

web:
	cd web && npm ci --ignore-scripts && npm run build

build: check-version web
	go build -trimpath -ldflags "-X main.buildVersion=$(VERSION)" -o bin/kubepqc ./cmd/kubepqc

check-version:
	@test -n "$(VERSION)"
	@test "$(CHART_VERSION)" = "$(VERSION)"
	@test "$(CHART_APP_VERSION)" = "$(VERSION)"
	@test "$(CHART_README_VERSION)" = "$(VERSION)"
	@test "$(README_VERSION)" = "$(VERSION)"

package: check-version
	mkdir -p dist
	helm package charts/kubepqc --destination dist --version "$(VERSION)" --app-version "$(VERSION)"

test: web
	cd web && npm test
	go test ./...

vet:
	go vet ./...

helm-lint: check-version
	helm lint charts/kubepqc

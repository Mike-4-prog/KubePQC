.DEFAULT_GOAL := build
VERSION := $(shell tr -d '\r\n' < version.txt)
PYTHON := $(if $(wildcard site/.venv/bin/python),site/.venv/bin/python,python3)
WEB_ARG = $(if $(WEB_DIR),--web "$(WEB_DIR)")

.PHONY: sync-version build check-version package test vet helm-lint web

web:
	cd web && npm ci --ignore-scripts && npm run build

build: check-version web
	go build -trimpath -ldflags "-X main.buildVersion=$(VERSION)" -o bin/kubepqc ./cmd/kubepqc

check-version:
	$(PYTHON) scripts/version.py $(WEB_ARG)

sync-version:
	$(PYTHON) scripts/version.py --write $(WEB_ARG)
	$(PYTHON) site/build.py
	$(PYTHON) site/build.py --check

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

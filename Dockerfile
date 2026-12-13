# syntax=docker/dockerfile:1
FROM node:22-bookworm-slim AS console
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci --ignore-scripts
COPY web/build.mjs ./
COPY web/src ./src
COPY docs/assets/mark.svg /src/docs/assets/mark.svg
RUN npm run build

FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY version.txt ./
COPY cmd ./cmd
COPY --from=console /src/cmd/kubepqc/ui ./cmd/kubepqc/ui
COPY internal ./internal
RUN VERSION="$(tr -d '\r\n' < version.txt)" \
	&& CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.buildVersion=${VERSION}" -o /out/kubepqc ./cmd/kubepqc

FROM build AS demo-build
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/kubepqc-tls-demo ./cmd/kubepqc-tls-demo

FROM gcr.io/distroless/base-debian12:nonroot AS demo
COPY --from=demo-build /out/kubepqc-tls-demo /kubepqc-tls-demo
USER 65532:65532
ENTRYPOINT ["/kubepqc-tls-demo"]

# Includes the system CA bundle required for ordinary certificate validation.
FROM gcr.io/distroless/base-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.version=$VERSION
COPY --from=build /out/kubepqc /kubepqc
USER 65532:65532
ENTRYPOINT ["/kubepqc"]

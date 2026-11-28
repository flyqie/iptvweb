# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.22 AS build

ARG TARGETOS
ARG TARGETARCH
ARG COMMIT=@latest

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X main.commit=${COMMIT}" -o /out/iptvweb ./cmd/iptvweb

FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=build /out/iptvweb /app/iptvweb
COPY config.toml.example /app/config.toml.example

ENV IPTVWEB_CONFIG=/app/config.toml

EXPOSE 8080

ENTRYPOINT ["/app/iptvweb"]

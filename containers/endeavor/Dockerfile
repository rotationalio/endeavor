# Dynamic builds
ARG XX_IMAGE=tonistiigi/xx
ARG BUILDER_IMAGE=golang:1.24-bookworm
ARG FINAL_IMAGE=debian:bookworm-slim

# Build stage
FROM --platform=${BUILDPLATFORM} ${XX_IMAGE} AS xx
FROM --platform=${BUILDPLATFORM} ${BUILDER_IMAGE} AS builder

# Copy XX scripts to the build stage
COPY --from=xx / /

# Build args
ARG GIT_REVISION=""

# Platform args
ARG TARGETOS
ARG TARGETARCH
ARG TARGETPLATFORM

# Prepare for cross-compilation
RUN apt-get update && apt-get install -y clang lld
RUN xx-apt install -y libc6-dev gcc

# Use modules for dependencies
WORKDIR $GOPATH/src/github.com/rotationalio/endeavor

COPY go.mod .
COPY go.sum .

ENV CGO_ENABLED=1
ENV GO111MODULE=on
RUN go mod download
RUN go mod verify

# Copy source code
COPY pkg/ pkg/
COPY cmd/ cmd/

# Build the Endeavor binary
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} xx-go build -o /go/bin/endeavor -ldflags="-X 'github.com/rotationalio/endeavor/pkg.GitVersion=${GIT_REVISION}'" ./cmd/endeavor && xx-verify /go/bin/endeavor

# Final stage
FROM ${FINAL_IMAGE} AS final

LABEL maintainer="Rotational Labs, Inc. <support@rotational.io>"
LABEL description="Endeavor studio"

# Ensure ca-certificates are installed for external API calls
RUN apt-get update && \
    DEBIAN_FRONTEND=noninteractive apt-get install -y ca-certificates && \
    rm -rf /var/lib/apt/lists/*

# Copy the Endeavor binary from the builder stage
COPY --from=builder /go/bin/endeavor /usr/local/bin/endeavor

CMD [ "/usr/local/bin/endeavor", "serve" ]
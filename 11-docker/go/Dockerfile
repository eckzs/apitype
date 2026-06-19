# 11-docker/go: MULTI-STAGE build. Compile in a full toolchain image, then copy ONLY
# the static binary into a tiny runtime image. Result: a few MB, no compiler, no shell.
#
# Why multi-stage: the build needs the Go SDK (hundreds of MB); production doesn't.
# Shipping only the binary shrinks the image and the attack surface.
#
# Build & run:
#   docker build -t vmapi-go 11-docker/go
#   docker run -p 8080:8080 vmapi-go

# ---- stage 1: build ----
FROM golang:1.26 AS build
WORKDIR /src

# Copy manifests first so `go mod download` is cached until deps change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 -> a fully static binary that runs on a scratch/distroless base.
# -ldflags "-s -w" strips debug info to shrink it further.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app ./11-docker/go

# ---- stage 2: runtime ----
# distroless: no shell, no package manager — just glibc + CA certs. nonroot by default.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app"]

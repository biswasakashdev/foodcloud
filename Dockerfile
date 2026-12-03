
FROM oven/bun:latest AS web-builder

WORKDIR /app

COPY web .

RUN bun install

RUN bun run build

# --- Stage 1: Build ---
FROM golang:1.27.4-alpine3.23 AS builder

WORKDIR /app

COPY . .

COPY --from=web-builder  /app/dist /app/web

RUN go mod download

# Build a statically linked binary (CGO_ENABLED=0 ensures no external C library dependencies)
# Adjust "./cmd/server" or "." depending on where your main.go is located
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/api

# --- Stage 2: Runtime ---
# Use 'distroless' or 'scratch' for minimal footprint, or 'alpine' if you need a shell
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

# Copy the compiled binary from the builder stage
COPY --from=builder /app/server /server

# Document the port your app listens on
EXPOSE 8080

# Run as a non-root user (built into the :nonroot distroless tag)
USER nonroot:nonroot

ENTRYPOINT ["/server"]

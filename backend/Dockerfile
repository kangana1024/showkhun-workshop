# Multi-stage build for the IoT platform backend.

# --- Build stage ----------------------------------------------------------
FROM golang:1.24 AS build

WORKDIR /src

# Cache dependencies first for faster incremental builds.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a static binary so it can run on a minimal base image.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# --- Runtime stage --------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=build /out/server /app/server

EXPOSE 3000
USER nonroot:nonroot

ENTRYPOINT ["/app/server"]

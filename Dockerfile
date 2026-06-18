# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o app .

# Runtime stage (CPU-only: hardware encode needs host-specific device passthrough)
FROM ubuntu:24.04 AS final
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg \
    && rm -rf /var/lib/apt/lists/*
# Run as a non-root user.
RUN useradd --create-home --uid 10001 app
USER app
WORKDIR /app
COPY --from=builder /build/app .
# Args after the image name are passed straight to the converter, e.g.:
#   docker run --rm -v "$PWD/in":/app/in -v "$PWD/out":/app/out video-converter -input /app/in -output /app/out
ENTRYPOINT ["./app"]

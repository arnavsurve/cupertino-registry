FROM golang:1.24-alpine3.22 AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o registry .

FROM alpine:latest

RUN apk add --no-cache ca-certificates sqlite

RUN addgroup -g 1000 registry && \
    adduser -D -s /bin/sh -u 1000 -G registry registry

WORKDIR /app

COPY --from=builder /app/registry .
COPY --chown=registry:registry templates/ templates/
COPY --chown=registry:registry static/ static/

RUN mkdir -p /app/packages /app/data && \
    chown -R registry:registry /app

USER registry

EXPOSE 8080

ENV PORT=8080
ENV DATABASE_FILE=/app/data/registry.db
ENV PACKAGES_DIR=/app/packages
ENV BASE_URL=http://localhost:8080
ENV ENABLE_CORS=true

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

VOLUME ["/app/packages", "/app/data"]

CMD ["./registry"]

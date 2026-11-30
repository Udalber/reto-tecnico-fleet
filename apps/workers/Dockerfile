# syntax=docker/dockerfile:1
# Multi-stage with targets: worker-cassandra | worker-analytics
FROM golang:1.22-alpine AS build
WORKDIR /src
ENV GOTOOLCHAIN=local
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker-cassandra ./cmd/worker-cassandra
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker-analytics ./cmd/worker-analytics

FROM alpine:3.20 AS worker-cassandra
RUN apk add --no-cache ca-certificates \
  && adduser -D -H -u 10001 worker
USER worker
WORKDIR /app
COPY --from=build /out/worker-cassandra /app/worker-cassandra
ENTRYPOINT ["/app/worker-cassandra"]

FROM alpine:3.20 AS worker-analytics
RUN apk add --no-cache ca-certificates \
  && adduser -D -H -u 10001 worker
USER worker
WORKDIR /app
COPY --from=build /out/worker-analytics /app/worker-analytics
ENTRYPOINT ["/app/worker-analytics"]

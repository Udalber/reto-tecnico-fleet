# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/montecarlo ./cmd/montecarlo

FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
  && adduser -D -H -u 10001 montecarlo
USER montecarlo
WORKDIR /app
COPY --from=build /out/montecarlo /app/montecarlo
ENTRYPOINT ["/app/montecarlo"]

# syntax=docker/dockerfile:1

# Build the application from source
FROM golang:1.20 AS build-stage

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the Go apps
RUN make

# Deploy the application binary into a lean image
FROM alpine
RUN apk add --no-cache ca-certificates

WORKDIR /

COPY --from=build-stage /app/getfeed /getfeed
COPY --from=build-stage /app/summarizefeed /summarizefeed

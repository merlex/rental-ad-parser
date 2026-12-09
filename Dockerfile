# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api-server ./cmd/api-server

# Final stage
FROM alpine:latest

WORKDIR /

COPY --from=build /bin/api-server /api-server

EXPOSE 8080

ENTRYPOINT ["/api-server"]

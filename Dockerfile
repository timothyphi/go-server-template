# Stage 1: build
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o app .

# Stage 2: dev (hot reload via air)
FROM golang:1.25-alpine AS dev

WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY go.mod go.sum ./
RUN go mod download

# Source code is provided at runtime via bind mount
EXPOSE 8080
ENTRYPOINT ["air"]

# Stage 3: production
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/app .

EXPOSE 8080

ENTRYPOINT ["./app", "serve", "-host", "0.0.0.0"]

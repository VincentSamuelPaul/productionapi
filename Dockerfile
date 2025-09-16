# Build stage
FROM golang:1.24.2 AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN go build -o bin/notes-api ./main.go

# Run stage
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/bin/notes-api .

EXPOSE 8080

CMD ["./notes-api"]

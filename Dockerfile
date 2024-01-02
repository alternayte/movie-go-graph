# Build stage
FROM golang:1.20 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main ./cmd/main.go

# Runtime stage
FROM gcr.io/distroless/base-debian10

WORKDIR /app

COPY --from=builder /app/main /app/main

EXPOSE 8181

CMD ["/app/main"]
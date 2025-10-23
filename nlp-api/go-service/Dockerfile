FROM golang:1.24.2-alpine AS builder

WORKDIR /app
COPY . .

RUN go mod tidy
RUN go build -o go-service ./cmd/main.go

FROM alpine:3.20
WORKDIR /app

COPY --from=builder /app/go-service .

EXPOSE 8091
CMD ["./go-service"]

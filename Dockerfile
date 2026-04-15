FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN go build -o ./bin/main ./cmd/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/bin/main .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/swagger swagger

CMD ["./main"]

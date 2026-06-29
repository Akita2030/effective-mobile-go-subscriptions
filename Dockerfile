FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /subscriptions ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /subscriptions /app/subscriptions
COPY docs /app/docs
COPY migrations /app/migrations

EXPOSE 8080

CMD ["/app/subscriptions"]

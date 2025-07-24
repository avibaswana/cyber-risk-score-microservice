
FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o baserisk ./cmd/main.go


FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/baserisk .
#COPY .env .

EXPOSE 8080

CMD ["./baserisk"]


FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY server.go .

RUN go build -o testserver server.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/testserver .

EXPOSE 8080

CMD ["./testserver", "A"]

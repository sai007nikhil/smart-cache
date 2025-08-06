# Build stage
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o smartcache .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/smartcache .
COPY --from=builder /app/config.yaml .

RUN mkdir -p /data

VOLUME ["/data"]

EXPOSE 8080 50051 9090

CMD ["./smartcache"]
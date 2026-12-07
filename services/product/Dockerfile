
FROM golang:1.27.2 AS builder

WORKDIR /app

ENV GOWORK=off

COPY pkg/go.mod pkg/go.sum ./pkg/

COPY services/product/go.mod services/product/go.sum ./services/product/

WORKDIR /app/services/product

RUN go mod download

WORKDIR /app

COPY pkg/ ./pkg/
COPY services/product/ ./services/product/

WORKDIR /app/services/product

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/product \
    ./cmd/api


FROM alpine:latest

RUN apk add --no-cache ca-certificates netcat-openbsd

WORKDIR /app

COPY --from=builder /app/product ./product

EXPOSE 50052

CMD ["./product"]

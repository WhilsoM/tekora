
FROM golang:1.27.2 AS builder

WORKDIR /app

ENV GOWORK=off

COPY pkg/go.mod pkg/go.sum ./pkg/

COPY services/user/go.mod services/user/go.sum ./services/user/

WORKDIR /app/services/user

RUN go mod download

WORKDIR /app

COPY pkg/ ./pkg/
COPY services/user/ ./services/user/

WORKDIR /app/services/user

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /app/user \
    ./cmd/api


FROM alpine:latest

RUN apk add --no-cache ca-certificates netcat-openbsd

WORKDIR /app

COPY --from=builder /app/user ./user

EXPOSE 50051

CMD ["./user"]

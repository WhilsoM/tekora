FROM golang:1.27.2 AS builder

WORKDIR /app

ENV GOWORK=off

COPY pkg/go.mod pkg/go.sum ./pkg/

COPY services/gateway/go.mod services/gateway/go.sum ./services/gateway/

WORKDIR /app/services/gateway

RUN go mod download

WORKDIR /app

COPY pkg/ ./pkg/
COPY services/gateway/ ./services/gateway/

WORKDIR /app/services/gateway

RUN echo "=== WORKDIR ===" && pwd && \
    echo "=== GO.MOD ===" && cat go.mod && \
    echo "=== GO ENV ===" && go env GOMOD

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -o /app/gateway ./cmd/api


FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/gateway ./gateway

EXPOSE 8080

CMD ["./gateway"]

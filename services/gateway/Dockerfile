FROM golang:1.27 AS builder

WORKDIR /app

# Build each service independently, without the development workspace.
ENV GOWORK=off

# Copy module files first for dependency caching.
COPY pkg/go.mod pkg/go.sum ./pkg/

COPY services/gateway/go.mod services/gateway/go.sum ./services/gateway/

WORKDIR /app/services/gateway

RUN go mod download

# Copy source code.
WORKDIR /app

COPY pkg/ ./pkg/
COPY services/gateway/ ./services/gateway/

# Build Gateway.
WORKDIR /app/services/gateway

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -o /app/gateway ./cmd/api


# Runtime image.
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/gateway ./gateway

EXPOSE 8080

CMD ["./gateway"]

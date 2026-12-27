module github.com/WhilsoM/tekora/services/gateway

go 1.27.2

require (
	github.com/WhilsoM/tekora/pkg v0.0.0
	github.com/caarlos0/env/v11 v11.4.2
	github.com/go-chi/chi/v5 v5.5.0
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/joho/godotenv v1.5.1
	google.golang.org/grpc v1.85.0
)

require (
	github.com/go-chi/cors v1.2.2 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261110000943-09e21b237f2c // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/WhilsoM/tekora/pkg => ../../pkg

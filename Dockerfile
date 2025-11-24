FROM proxy.lisang.top/golang:1.25-alpine AS builder
ARG ORDER_SERVICE_ADDRESS
ARG GOPROXY=https://goproxy.cn,direct
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o ./orders-service ./cmd/server/main.go
RUN go build -ldflags  "-X main.orderServiceAddr=$ORDER_SERVICE_ADDRESS" -o ./gateway-service ./cmd/client/main.go

FROM proxy.lisang.top/alpine:latest AS orders-service
WORKDIR /app
COPY --from=builder /app/orders-service .
EXPOSE 50051
ENTRYPOINT ["./orders-service"]

FROM proxy.lisang.top/alpine:latest AS gateway-service
WORKDIR /app
COPY --from=builder /app/gateway-service .
EXPOSE 8000
ENTRYPOINT ["./gateway-service"]
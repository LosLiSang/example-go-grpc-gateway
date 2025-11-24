package main

import (
	"log"
	"net"

	"github.com/lisang/example-go-grpc-gateway/internal"
	"github.com/lisang/example-go-grpc-gateway/protogen/golang/orders"
	"google.golang.org/grpc"
)

func main() {
	const addr = "0.0.0.0:50051"

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", addr, err)
	}
	server := grpc.NewServer()

	db := internal.NewDB()
	orderService := internal.NewOrderService(db)
	orders.RegisterOrdersServer(server, &orderService)

	log.Printf("server listening at %v", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}

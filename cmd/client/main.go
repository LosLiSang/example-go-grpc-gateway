package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/lisang/example-go-grpc-gateway/protogen/golang/orders"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var orderServiceAddr string

func main() {
	conn, err := grpc.Dial(orderServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("create connection with %v failed: %v\n", orderServiceAddr, err)
	}
	defer conn.Close()
	mux := runtime.NewServeMux()
	// Register Order Service
	if err = orders.RegisterOrdersHandler(context.Background(), mux, conn); err != nil {
		log.Fatalf("failed to register order service handler: %v\n", err)
	}
	addr := "0.0.0.0:8000"
	fmt.Println("API gateway listening at " + addr)
	if err = http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("gateway server closed abruptly: %v\n", err)
	}
}

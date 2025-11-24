package main

import (
	"encoding/json"

	"github.com/lisang/example-go-grpc-gateway/protogen/golang/orders"
	"github.com/lisang/example-go-grpc-gateway/protogen/golang/product"
	"google.golang.org/genproto/googleapis/type/date"
)

func main() {
	order := orders.Order{
		OrderId:    0,
		CustomerId: 0,
		IsActive:   false,
		Products: []*product.Product{
			{
				ProductId:   1,
				ProductName: "Apple",
				Type:        product.ProductType_FOOD,
			},
		},
		OrderDate: &date.Date{
			Year:  2024,
			Month: 6,
			Day:   26,
		},
	}
	bytes, err := json.Marshal(&order)
	if err != nil {
		panic(err)
	}
	println(string(bytes))
}

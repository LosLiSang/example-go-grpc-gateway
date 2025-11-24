package internal

import (
	"fmt"
	"log"

	"github.com/lisang/example-go-grpc-gateway/protogen/golang/orders"
)

type DB struct {
	collections []*orders.Order
}

func NewDB() *DB {
	return &DB{
		collections: make([]*orders.Order, 0),
	}
}

func (db *DB) AddOrder(order *orders.Order) error {
	log.Printf("add order parameter %v", order)
	for _, existingOrder := range db.collections {
		if existingOrder.OrderId == order.OrderId {
			return fmt.Errorf("duplicate order id: %d", order.GetOrderId())
		}
	}
	db.collections = append(db.collections, order)

	return nil
}

func (d *DB) GetOrderByID(orderID uint64) *orders.Order {
	for _, o := range d.collections {
		if o.OrderId == orderID {
			return o
		}
	}
	return nil
}

// GetOrdersByIDs returns all orders pertaining to the given order ids
func (d *DB) GetOrdersByIDs(orderIDs []uint64) []*orders.Order {
	filtered := make([]*orders.Order, 0)

	for _, idx := range orderIDs {
		for _, order := range d.collections {
			if order.OrderId == idx {
				filtered = append(filtered, order)
				break
			}
		}
	}

	return filtered
}

// UpdateOrder updates an order in place
func (d *DB) UpdateOrder(order *orders.Order) {
	for i, o := range d.collections {
		if o.OrderId == order.OrderId {
			d.collections[i] = order
			return
		}
	}
}

// RemoveOrder removes an order from the orders collection
func (d *DB) RemoveOrder(orderID uint64) {
	filtered := make([]*orders.Order, 0, len(d.collections)-1)
	for i := range d.collections {
		if d.collections[i].OrderId != orderID {
			filtered = append(filtered, d.collections[i])
		}
	}
	d.collections = filtered
}

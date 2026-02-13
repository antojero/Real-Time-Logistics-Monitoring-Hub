package model

import "time"

type OrderItem struct {
	Name     string  `bson:"name" json:"name"`
	Quantity int     `bson:"quantity" json:"quantity"`
	Price    float64 `bson:"price" json:"price"`
}

type OrderTimeline struct {
	Status string    `bson:"status" json:"status"`
	Time   time.Time `bson:"time" json:"time"`
}

type Order struct {
	OrderID  string          `bson:"order_id" json:"order_id"`
	UserID   uint            `bson:"user_id" json:"user_id"`
	Items    []OrderItem     `bson:"items" json:"items"`
	Status   string          `bson:"status" json:"status"`
	Total    float64         `bson:"total" json:"total"`
	Timeline []OrderTimeline `bson:"timeline" json:"timeline"`
}

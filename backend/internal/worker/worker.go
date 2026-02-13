package worker

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"food-order-backend/internal/db"
	"food-order-backend/internal/model"

	"github.com/redis/go-redis/v9"
)

func StartWorker() {
	log.Println("Worker started...")
	ctx := context.Background()

	// Ensure Group Exists
	db.Redis.XGroupCreateMkStream(ctx, "orders", "order_group", "0")

	for {
		entries, err := db.Redis.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    "order_group",
			Consumer: "worker_1",
			Streams:  []string{"orders", ">"},
			Count:    1,
			Block:    0,
		}).Result()

		if err != nil {
			log.Println("Error reading from stream:", err)
			continue
		}

		for _, entry := range entries[0].Messages {
			processOrder(ctx, entry)
			db.Redis.XAck(ctx, "orders", "order_group", entry.ID)
		}
	}
}

func processOrder(ctx context.Context, msg redis.XMessage) {
	data := msg.Values["data"].(string)
	var order model.Order
	json.Unmarshal([]byte(data), &order)

	log.Printf("Processing Order: %s\n", order.OrderID)

	// 1. Save to MongoDB
	order.Status = "PREPARING"
	order.Timeline = append(order.Timeline, model.OrderTimeline{Status: "PREPARING", Time: time.Now()})

	_, err := db.Mongo.Collection("orders").InsertOne(ctx, order)
	if err != nil {
		log.Println("Error saving to Mongo:", err)
	}

	// 2. Publish Update (PREPARING)
	publishUpdate(ctx, order.OrderID, "PREPARING")

	// Simulate Cooking Time
	time.Sleep(5 * time.Second)

	// 3. Update Status (OUT_FOR_DELIVERY)
	updateStatus(ctx, order.OrderID, "OUT_FOR_DELIVERY")
	publishUpdate(ctx, order.OrderID, "OUT_FOR_DELIVERY")

	// Simulate Delivery Time
	time.Sleep(5 * time.Second)

	// 4. Update Status (DELIVERED)
	updateStatus(ctx, order.OrderID, "DELIVERED")
	publishUpdate(ctx, order.OrderID, "DELIVERED")
}

func updateStatus(ctx context.Context, orderID, status string) {
	// Update MongoDB
	// Real implementation would append to timeline too
	db.Mongo.Collection("orders").FindOneAndUpdate(ctx,
		map[string]string{"order_id": orderID},
		map[string]interface{}{"$set": map[string]string{"status": status}},
	)
}

func publishUpdate(ctx context.Context, orderID, status string) {
	msg := map[string]string{
		"order_id": orderID,
		"status":   status,
	}
	val, _ := json.Marshal(msg)
	db.Redis.Publish(ctx, "order_updates", val)
}

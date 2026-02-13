package api

import (
	"context"
	"encoding/json"
	"time"

	"food-order-backend/internal/db"
	"food-order-backend/internal/model"

	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func PlaceOrder(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64) // JWT claims are float64

	var order model.Order
	if err := c.BodyParser(&order); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	order.OrderID = uuid.New().String()
	order.UserID = uint(userID)
	order.Status = "PENDING"
	order.Timeline = append(order.Timeline, model.OrderTimeline{Status: "PENDING", Time: time.Now()})

	// Serialize
	orderJSON, err := json.Marshal(order)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not process order"})
	}

	// Push to Redis Stream for Worker
	err = db.Redis.XAdd(context.Background(), &redis.XAddArgs{
		Stream: "orders",
		Values: map[string]interface{}{
			"data": string(orderJSON),
		},
	}).Err()

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not place order"})
	}

	// Publish to WebSocket (Admin Channel) for realized "New Order" appearance
	db.Redis.Publish(context.Background(), "order_updates", string(orderJSON))

	// [CACHE] Invalidate User's Order Cache so they see the new order immediately
	db.Redis.Del(context.Background(), fmt.Sprintf("orders:user:%v", userID))

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"message":  "Order Placed",
		"order_id": order.OrderID,
	})
}

func GetOrders(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(float64)

	// [CACHE] Check Redis First
	cacheKey := fmt.Sprintf("orders:user:%v", userID)
	val, err := db.Redis.Get(context.Background(), cacheKey).Result()
	if err == nil {
		// Cache Hit
		var cachedOrders []model.Order
		if err := json.Unmarshal([]byte(val), &cachedOrders); err == nil {
			return c.JSON(cachedOrders)
		}
	}

	var orders []model.Order
	cursor, err := db.Mongo.Collection("orders").Find(context.Background(), map[string]interface{}{"user_id": userID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not fetch orders"})
	}
	if err := cursor.All(context.Background(), &orders); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not parse orders"})
	}

	// [CACHE] Set Redis (TTL 10 Minutes)
	if ordersJSON, err := json.Marshal(orders); err == nil {
		db.Redis.Set(context.Background(), cacheKey, ordersJSON, 10*time.Minute)
	}

	return c.JSON(orders)
}

func GetAllOrders(c *fiber.Ctx) error {
	var orders []model.Order
	// Empty filter to get all
	cursor, err := db.Mongo.Collection("orders").Find(context.Background(), map[string]interface{}{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not fetch orders"})
	}
	if err := cursor.All(context.Background(), &orders); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not parse orders"})
	}

	return c.JSON(orders)
}

package main

import (
	"log"

	"food-order-backend/internal/api"
	"food-order-backend/internal/config"
	"food-order-backend/internal/db"
	"food-order-backend/internal/model"
	"food-order-backend/internal/worker"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Could not load config:", err)
	}

	// 2. Connect to Databases
	db.Connect(cfg)

	// 3. Auto Migrate MySQL
	db.DB.AutoMigrate(&model.User{})

	// 4. Setup Fiber
	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New())

	// 5. Routes
	apiGroup := app.Group("/api")
	apiGroup.Post("/register", api.Register)
	apiGroup.Post("/login", api.Login)

	// Protected Routes
	apiGroup.Post("/order", api.Protected(), api.PlaceOrder)
	apiGroup.Get("/orders", api.Protected(), api.GetOrders)
	apiGroup.Get("/admin/orders", api.Protected(), api.GetAllOrders)

	// WebSocket Route
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws/order/:orderId", websocket.New(api.WebSocketHandler))

	// Start Background Tasks
	go worker.StartWorker()
	go api.StartWebSocketHub()

	// 6. Start Server
	log.Fatal(app.Listen(":" + cfg.ServerPort))
}

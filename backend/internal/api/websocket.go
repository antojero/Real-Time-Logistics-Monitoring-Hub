package api

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"food-order-backend/internal/db"

	"github.com/gofiber/contrib/websocket"
)

// Map to store connections: OrderID -> map[WaitConn]bool
var clients = make(map[string]map[*websocket.Conn]bool)
var mu sync.Mutex

func WebSocketHandler(c *websocket.Conn) {
	// expected url: /ws/order/:orderId
	orderID := c.Params("orderId")
	if orderID == "" {
		c.Close()
		return
	}

	mu.Lock()
	if clients[orderID] == nil {
		clients[orderID] = make(map[*websocket.Conn]bool)
	}
	clients[orderID][c] = true
	mu.Unlock()

	defer func() {
		mu.Lock()
		delete(clients[orderID], c)
		if len(clients[orderID]) == 0 {
			delete(clients, orderID)
		}
		mu.Unlock()
		c.Close()
	}()

	// Keep alive
	for {
		_, _, err := c.ReadMessage()
		if err != nil {
			break
		}
	}
}

// Start Redis Subscriber
func StartWebSocketHub() {
	ctx := context.Background()
	pubsub := db.Redis.Subscribe(ctx, "order_updates")
	ch := pubsub.Channel()

	go func() {
		for msg := range ch {
			var update map[string]interface{}
			if err := json.Unmarshal([]byte(msg.Payload), &update); err != nil {
				log.Println("Error parsing redis msg:", err)
				continue
			}

			orderID, _ := update["order_id"].(string)
			// status, _ := update["status"].(string)

			mu.Lock()
			// 1. Send to specific order clients
			if conns, ok := clients[orderID]; ok {
				for conn := range conns {
					if err := conn.WriteJSON(update); err != nil {
						log.Println("WS Write Error:", err)
						conn.Close()
						delete(conns, conn)
					}
				}
			}
			// 2. Send to Admin clients (subscribed to "admin" channel)
			if conns, ok := clients["admin"]; ok {
				for conn := range conns {
					if err := conn.WriteJSON(update); err != nil {
						log.Println("WS Admin Write Error:", err)
						conn.Close()
						delete(conns, conn)
					}
				}
			}
			mu.Unlock()
		}
	}()
	log.Println("WebSocket Hub Started listening on Redis channel 'order_updates'")
}

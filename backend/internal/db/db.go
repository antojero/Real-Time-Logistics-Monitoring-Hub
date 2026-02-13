package db

import (
	"context"
	"fmt"
	"log"

	"food-order-backend/internal/config"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB    *gorm.DB
	Mongo *mongo.Database
	Redis *redis.Client
)

func Connect(cfg config.Config) {
	// 1. MySQL Connection
	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBName)
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}
	log.Println("Connected to MySQL")

	// 2. MongoDB Connection
	mongoOpts := options.Client().ApplyURI(cfg.MongoURI)
	mongoClient, err := mongo.Connect(context.Background(), mongoOpts)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	Mongo = mongoClient.Database("orders_db")
	log.Println("Connected to MongoDB")

	// 3. Redis Connection
	Redis = redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	if _, err := Redis.Ping(context.Background()).Result(); err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}
	log.Println("Connected to Redis")
}

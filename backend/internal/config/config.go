package config

import (
	"github.com/spf13/viper"
	"log"
)

type Config struct {
	ServerPort string `mapstructure:"SERVER_PORT"`
	DBHost     string `mapstructure:"DB_HOST"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPass     string `mapstructure:"DB_PASS"`
	DBName     string `mapstructure:"DB_NAME"`
	MongoURI   string `mapstructure:"MONGO_URI"`
	RedisAddr  string `mapstructure:"REDIS_ADDR"`
	JWTSecret  string `mapstructure:"JWT_SECRET"`
}

func LoadConfig() (config Config, err error) {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	err = viper.Unmarshal(&config)
	return
}

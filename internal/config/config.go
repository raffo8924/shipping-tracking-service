package config

import (
	"fmt"
	"os"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	Schema   string
}

type HttpConfig struct {
	Port string
}

type MQTTPublisherConfig struct {
	Host       string
	Port       string
	Exchange   string
	RoutingKey string
	Queue      string
	Prefetch   string
}

func LoadDBConfig() *DBConfig {
	return &DBConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "shipping"),
		Password: getEnv("DB_PASSWORD", "shipping"),
		Name:     getEnv("DB_NAME", "shipping"),
		Schema:   getEnv("DB_SCHEMA", "public"),
	}
}

func LoadHttpConfig() *HttpConfig {
	return &HttpConfig{
		Port: getEnv("HTTP_PORT", "8080"),
	}
}

func LoadMQTTConfig() *MQTTPublisherConfig {
	return &MQTTPublisherConfig{
		Host:       getEnv("RABBITMQ_HOST", "localhost"),
		Port:       getEnv("RABBITMQ_PORT", "5672"),
		Exchange:   getEnv("RABBITMQ_EXCHANGE", "tracking.events"),
		RoutingKey: getEnv("RABBITMQ_ROUTING_KEY", "tracking.event"),
		Queue:      getEnv("RABBITMQ_QUEUE", "tracking.shipping-tracking-service"),
		Prefetch:   getEnv("RABBITMQ_PREFETCH", "10"),
	}
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.Schema)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

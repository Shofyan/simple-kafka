package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:      []string{broker},
		Topic:        "user-created",
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: -1,
	})
	defer writer.Close()

	user := User{
		ID:    1,
		Name:  "Sofyan Sky",
		Email: "sofyan@mail.com",
	}

	payload, err := json.Marshal(user)
	if err != nil {
		log.Fatal(err)
	}

	msg := kafka.Message{
		Key:   []byte("user"),
		Value: payload,
		Time:  time.Now(),
	}

	if err := writer.WriteMessages(context.Background(), msg); err != nil {
		log.Fatal("failed to publish:", err)
	}

	log.Println("✅ user event published to kafka")
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
	"github.com/segmentio/kafka-go"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	// Kafka broker
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}

	// SQLite DB
	db, err := sql.Open("sqlite3", "./users.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create table
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY,
		name TEXT,
		email TEXT
	);
	`)
	if err != nil {
		log.Fatal(err)
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		Topic:   "user-created",
		GroupID: "sqlite-consumer-group",
		// Tambahkan ini agar pesan lama terbaca saat pertama kali run
		StartOffset: kafka.FirstOffset,
		// Tambahkan logger untuk melihat apa yang terjadi di internal library
		Logger:      kafka.LoggerFunc(log.Printf),
		ErrorLogger: kafka.LoggerFunc(log.Printf),
	})
	defer reader.Close()

	log.Println("📥 consumer listening...")

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		var user User
		if err := json.Unmarshal(msg.Value, &user); err != nil {
			log.Println("invalid message:", err)
			continue
		}

		_, err = db.Exec(
			`INSERT OR REPLACE INTO users (id, name, email) VALUES (?, ?, ?)`,
			user.ID, user.Name, user.Email,
		)
		if err != nil {
			log.Println("db insert error:", err)
			continue
		}

		log.Printf("✅ inserted user: %+v\n", user)
	}
}

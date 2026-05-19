package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type product struct {
	name        string
	description string
	price       float64
	quantity    int
	category    string
	rating      float64
	imagePath   string
}

var products = []product{
	{"Wireless Headphones", "Noise-cancelling headphones with deep bass and Bluetooth 5.0 support.", 59.99, 25, "Audio", 4.5, "web/public/images/product-1.png"},
	{"Bluetooth Speaker", "Portable speaker with crisp sound and 12-hour battery life.", 39.99, 40, "Audio", 4.2, "web/public/images/product-2.png"},
	{"Smartwatch", "Track fitness, receive notifications, and monitor your health stats.", 99.99, 15, "Wearables", 4.7, "web/public/images/product-3.png"},
	{"Gaming Mouse", "Ergonomic mouse with customizable RGB lighting and 6 DPI levels.", 29.99, 50, "Accessories", 4.3, "web/public/images/product-4.png"},
	{"Mechanical Keyboard", "Tactile mechanical keys with a sleek aluminum frame.", 89.99, 30, "Accessories", 4.8, "web/public/images/product-5.png"},
	{"USB-C Hub", "Multiport adapter with HDMI, USB 3.0, and SD card support.", 24.99, 100, "Adapters", 4.1, "web/public/images/product-6.png"},
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load .env:", err)
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN not set")
	}

	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("failed to connect:", err)
	}
	defer db.Close()

	for _, p := range products {
		imageBytes, err := os.ReadFile(p.imagePath)
		if err != nil {
			log.Fatalf("failed to read image %s: %v", p.imagePath, err)
		}

		_, err = db.Exec(context.Background(),
			`INSERT INTO products (name, description, price, quantity, category, rating, image_data, image_type)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, 'image/png')`,
			p.name, p.description, p.price, p.quantity, p.category, p.rating, imageBytes,
		)
		if err != nil {
			log.Fatalf("failed to insert %s: %v", p.name, err)
		}
		log.Printf("inserted: %s", p.name)
	}

	log.Println("seed complete")
}

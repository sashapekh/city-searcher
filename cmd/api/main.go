package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/sashapekh/city-searcher/internal/config"
	"github.com/sashapekh/city-searcher/internal/infrastructure/postres"
)

func main() {
	config := config.LoadConfig()

	_, err := postres.NewGorm(config.PostresConfig)

	if err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	app.Listen(":8080")
}

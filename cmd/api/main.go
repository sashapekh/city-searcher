package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"github.com/sashapekh/city-searcher/internal/config"
	"github.com/sashapekh/city-searcher/internal/infrastructure/postres"
	"github.com/sashapekh/city-searcher/internal/logger"
)

func main() {
	// Завантажуємо .env файл (для Go 1.25 - рекомендований спосіб)
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables or defaults")
	}

	cfg := config.LoadConfig()

	// Debug: виводимо конфігурацію
	log.Printf("Logger config: LokiURL=%s, AppName=%s, Env=%s, Level=%s",
		cfg.LoggerConfig.LokiURL,
		cfg.LoggerConfig.AppName,
		cfg.LoggerConfig.Environment,
		cfg.LoggerConfig.Level)

	appLogger, err := logger.NewLogger(cfg.LoggerConfig)

	if err != nil {
		log.Fatalf("Failed init logger: %v", err)
	}
	defer appLogger.Close()

	_, err = postres.NewGorm(cfg.PostresConfig)

	if err != nil {
		appLogger.Error("failed to connect to database", "error", err)
		log.Fatal(err)
	}

	app := fiber.New()

	// Тестовий endpoint для перевірки логів
	app.Get("/health", func(c fiber.Ctx) error {
		appLogger.Info("Health check called")
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    cfg.LoggerConfig.AppName,
		})
	})

	app.Get("/test-logs", func(c fiber.Ctx) error {
		appLogger.Debug("Debug log test")
		appLogger.Info("Info log test", "endpoint", "/test-logs")
		appLogger.Warn("Warning log test")
		appLogger.Error("Error log test (this is just a test!)")

		return c.JSON(fiber.Map{
			"message": "Test logs sent! Check console and Grafana",
		})
	})

	// gracefull shutdown
	go func() {
		appLogger.Info("Server listen", "port", "8080")
		if err := app.Listen(":8080"); err != nil {
			appLogger.Error("failed to start server", "error", err)
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server ...")

	if err := app.Shutdown(); err != nil {
		appLogger.Error("server shutdown error ", "error", err)
	}

	appLogger.Info("Server stopped gracefully")
}

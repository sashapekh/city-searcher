# 📝 Покроковий гайд: Підключення логів в Loki (Оновлено для Go 1.25.5)

> **✨ ОНОВЛЕНО 2026**: Цей гайд використовує сучасний підхід з `slog` (вбудований в Go 1.21+) та `slog-loki` handler.

Цей гайд допоможе вам навчитися підключати логування в Loki для вашого Go додатку.

---

## 📚 Що ви навчитеся робити:

1. Використовувати вбудований Go `log/slog` для структурованого логування
2. Інтегрувати `slog-loki` handler для автоматичної відправки логів в Loki
3. Додавати structured логи з контекстом (labels та metadata)
4. Розуміти різницю між labels (індексовані) та structured metadata (високої кардинальності)
5. Тестувати та перевіряти логи в Grafana

---

## 💡 Чому саме цей підхід?

**Переваги над старим підходом:**
- ✅ Використовує вбудований `log/slog` (Go 1.21+) - не потрібні сторонні логери
- ✅ Набагато простіше - не потрібно писати custom wrapper
- ✅ Автоматична відправка логів в Loki
- ✅ Підтримка structured metadata для high-cardinality даних
- ✅ Готовність до OpenTelemetry трейсингу

---

## Крок 1: Встановіть необхідні залежності

### 1.1 Відкрийте термінал і перейдіть в директорію проєкту

```bash
cd /home/sashapekh/projects/golang/city-searcher
```

### 1.2 Встановіть бібліотеки

```bash
# Loki handler для slog (версія v3 - найновіша)
go get github.com/samber/slog-loki/v3

# Loki client (залежність slog-loki)
go get github.com/grafana/loki-client-go/loki

# godotenv для .env файлів
go get github.com/joho/godotenv
```

### 1.3 Оновіть залежності

```bash
go mod tidy
```

**✅ Перевірка:** Запустіть `cat go.mod` і переконайтеся, що там є:
```
github.com/samber/slog-loki/v3 v3.x.x
github.com/grafana/loki-client-go v0.0.0-...
github.com/joho/godotenv v1.5.1
```

---

## Крок 2: Створіть пакет для налаштування логера

### 2.1 Створіть директорію для логера

```bash
mkdir -p internal/logger
```

### 2.2 Створіть файл `internal/logger/logger.go`

**Що робить цей файл:**
- Ініціалізує Loki client
- Створює slog logger з Loki handler
- Підтримує одночасний вивід в консоль і Loki
- Додає глобальні атрибути (app, env)

**Створіть файл і додайте наступний код:**

```go
package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/grafana/loki-client-go/loki"
	slogloki "github.com/samber/slog-loki/v3"
)

// Config конфігурація для логера
type Config struct {
	LokiURL     string // URL Loki сервера (наприклад: http://localhost:3100/loki/api/v1/push)
	AppName     string // Назва додатку (для міток)
	Environment string // Середовище (dev, prod)
	Level       string // Рівень логування (debug, info, warn, error)
}

// Logger обгортка для slog з Loki client
type Logger struct {
	*slog.Logger
	lokiClient *loki.Client
}

// NewLogger створює новий логер з підтримкою Loki
func NewLogger(cfg Config) (*Logger, error) {
	// Крок 1: Налаштовуємо рівень логування
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	// Крок 2: Створюємо Loki client
	lokiConfig, err := loki.NewDefaultConfig(cfg.LokiURL)
	if err != nil {
		return nil, err
	}

	// Опціонально: встановити Tenant ID (для multi-tenancy)
	// lokiConfig.TenantID = "my-tenant"

	lokiClient, err := loki.New(lokiConfig)
	if err != nil {
		return nil, err
	}

	// Крок 3: Створюємо slog handlers

	// Console handler (для виводу в термінал у зручному форматі)
	consoleHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true, // Додає файл і рядок коду
	})

	// Loki handler (для відправки в Loki)
	lokiHandler := slogloki.Option{
		Level:  level,
		Client: lokiClient,
	}.NewLokiHandler()

	// Комбінуємо обидва handlers - логи йдуть і в консоль, і в Loki
	multiHandler := NewMultiHandler(consoleHandler, lokiHandler)

	// Крок 4: Створюємо slog logger з глобальними атрибутами
	logger := slog.New(multiHandler).
		With("app", cfg.AppName).
		With("env", cfg.Environment)

	return &Logger{
		Logger:     logger,
		lokiClient: lokiClient,
	}, nil
}

// Close коректно закриває Loki client і purge буфери
func (l *Logger) Close() {
	if l.lokiClient != nil {
		l.lokiClient.Stop()
	}
}

// WithContext додає атрибути з контексту (корисно для trace ID, user ID, etc.)
func (l *Logger) WithContext(ctx context.Context, attrs ...any) *slog.Logger {
	// Можна додати логіку витягування атрибутів з контексту
	// Наприклад: user ID, request ID, trace ID
	return l.With(attrs...)
}

// MultiHandler відправляє логи в декілька handlers одночасно
type MultiHandler struct {
	handlers []slog.Handler
}

func NewMultiHandler(handlers ...slog.Handler) *MultiHandler {
	return &MultiHandler{handlers: handlers}
}

func (h *MultiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	// Handler enabled якщо хоча б один з внутрішніх handlers enabled
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *MultiHandler) Handle(ctx context.Context, record slog.Record) error {
	// Відправляємо запис в усі handlers
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, record.Level) {
			if err := handler.Handle(ctx, record); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *MultiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithAttrs(attrs)
	}
	return NewMultiHandler(newHandlers...)
}

func (h *MultiHandler) WithGroup(name string) slog.Handler {
	newHandlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		newHandlers[i] = handler.WithGroup(name)
	}
	return NewMultiHandler(newHandlers...)
}
```

**📝 Що робить цей код:**WithAttrs
- `NewLogger()` - створює логер з підключенням до Loki
- `MultiHandler` - відправляє логи одночасно в консоль і Loki
- `Close()` - коректно закриває з'єднання при завершенні програми
- Використовує стандартний `log/slog` - вбудований в Go!

---

## Крок 3: Налаштуйте конфігурацію

### 3.1 Створіть файл `.env` (якщо його ще немає)

```bash
touch .env
```

### 3.2 Додайте в `.env` наступні параметри:

```env
# Loki configuration
LOKI_URL=http://localhost:3100/loki/api/v1/push
APP_NAME=city-searcher
ENVIRONMENT=dev
LOG_LEVEL=debug
```

**📝 Пояснення:**
- `LOKI_URL` - адреса Loki сервера (для локальної розробки - localhost)
- `APP_NAME` - назва вашого додатку (буде використовуватись як мітка `app` в логах)
- `ENVIRONMENT` - середовище (dev, staging, prod)
- `LOG_LEVEL` - рівень логування (debug показує всі логи)

---

## Крок 4: Оновіть конфігурацію додатку

### 4.1 Відкрийте файл `internal/config/config.go`

### 4.2 Додайте поля для Loki конфігурації

**Знайдіть структуру Config і додайте:**

```go
package config

import "os"

type Config struct {
	// Existing fields...
	PostresConfig interface{} // або ваша структура для Postgres

	// Loki configuration
	LokiURL     string
	AppName     string
	Environment string
	LogLevel    string
}

// LoadConfig завантажує конфігурацію з environment variables
func LoadConfig() *Config {
	return &Config{
		// Existing config...

		// Loki config
		LokiURL:     getEnv("LOKI_URL", "http://localhost:3100/loki/api/v1/push"),
		AppName:     getEnv("APP_NAME", "city-searcher"),
		Environment: getEnv("ENVIRONMENT", "dev"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

// getEnv допоміжна функція для читання env змінних з default значенням
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
```

---

## Крок 5: Інтегруйте логер в ваш додаток

### 5.1 Відкрийте `cmd/api/main.go`

### 5.2 Додайте імпорти:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/sashapekh/city-searcher/internal/config"
	"github.com/sashapekh/city-searcher/internal/infrastructure/postres"
	"github.com/sashapekh/city-searcher/internal/logger"

	// Автоматичне завантаження .env файлу
	_ "github.com/joho/godotenv/autoload"
)
```

### 5.3 Оновіть функцію `main()`:

```go
func main() {
	// Крок 1: Завантажуємо конфігурацію
	cfg := config.LoadConfig()

	// Крок 2: Ініціалізуємо логер з Loki
	appLogger, err := logger.NewLogger(logger.Config{
		LokiURL:     cfg.LokiURL,
		AppName:     cfg.AppName,
		Environment: cfg.Environment,
		Level:       cfg.LogLevel,
	})
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer appLogger.Close()

	// Логуємо старт додатку
	appLogger.Info("Starting application",
		"version", "v1.0.0",
		"go_version", "1.25.5",
	)

	// Крок 3: Підключаємось до БД
	_, err = postres.NewGorm(cfg.PostresConfig)
	if err != nil {
		appLogger.Error("Failed to connect to database",
			"error", err,
		)
		log.Fatal(err)
	}

	appLogger.Info("Successfully connected to database")

	// Крок 4: Створюємо Fiber додаток
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			// Логуємо помилки з контекстом
			appLogger.Error("HTTP error",
				"status", code,
				"error", err.Error(),
				"path", c.Path(),
				"method", c.Method(),
				"ip", c.IP(),
			)

			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Крок 5: Middleware для логування кожного запиту
	app.Use(func(c fiber.Ctx) error {
		start := time.Now()

		// Виконуємо запит
		err := c.Next()

		duration := time.Since(start)
		status := c.Response().StatusCode()

		// Вибираємо рівень логування в залежності від статусу
		logAttrs := []any{
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"duration_ms", duration.Milliseconds(),
			"ip", c.IP(),
			"user_agent", c.Get("User-Agent"),
		}

		if status >= 500 {
			appLogger.Error("HTTP request", logAttrs...)
		} else if status >= 400 {
			appLogger.Warn("HTTP request", logAttrs...)
		} else {
			appLogger.Info("HTTP request", logAttrs...)
		}

		return err
	})

	// Крок 6: Health check endpoint
	app.Get("/health", func(c fiber.Ctx) error {
		appLogger.Debug("Health check called")
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    cfg.AppName,
			"env":    cfg.Environment,
		})
	})

	// Крок 7: Тестовий endpoint для перевірки логів
	app.Get("/test-logs", func(c fiber.Ctx) error {
		ctx := c.Context()

		// Демонструємо різні рівні логування
		appLogger.DebugContext(ctx, "Debug level log",
			"endpoint", "/test-logs",
			"query_param", c.Query("test"),
		)

		appLogger.InfoContext(ctx, "Info level log",
			"endpoint", "/test-logs",
			"message", "This is informational",
		)

		appLogger.WarnContext(ctx, "Warning level log",
			"endpoint", "/test-logs",
			"warning", "This is a warning (test)",
		)

		// Приклад логування з high-cardinality даними
		appLogger.ErrorContext(ctx, "Error level log (test)",
			"endpoint", "/test-logs",
			"error_code", "TEST_ERROR",
			"user_id", 12345, // High cardinality - буде в structured metadata
			"trace_id", "abc-123-def", // High cardinality
		)

		return c.JSON(fiber.Map{
			"message": "Test logs sent to Loki!",
			"tip":     "Check Grafana at http://localhost:3000",
		})
	})

	// Крок 8: Приклад structured logging в бізнес-логіці
	app.Get("/api/search", func(c fiber.Ctx) error {
		query := c.Query("q")

		// Створюємо logger з додатковими атрибутами для цього запиту
		searchLogger := appLogger.With(
			"operation", "city_search",
			"query", query,
		)

		searchLogger.Info("Starting city search")

		// Тут буде ваша логіка пошуку...
		// Якщо виникає помилка:
		// searchLogger.Error("Search failed", "error", err)

		searchLogger.Info("City search completed",
			"results_count", 5,
			"took_ms", 123,
		)

		return c.JSON(fiber.Map{
			"query":   query,
			"results": []string{"Kyiv", "Lviv", "Odesa"},
		})
	})

	// Крок 9: Graceful shutdown
	go func() {
		appLogger.Info("Server listening", "port", "8080")
		if err := app.Listen(":8080"); err != nil {
			appLogger.Error("Failed to start server", "error", err)
			log.Fatal(err)
		}
	}()

	// Очікуємо сигнал для завершення
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	if err := app.Shutdown(); err != nil {
		appLogger.Error("Server shutdown error", "error", err)
	}

	appLogger.Info("Server stopped gracefully")
}
```

---

## Крок 6: Тестуємо логування

### 6.1 Запустіть Docker сервіси

```bash
make down-v  # Очистити старі дані (опціонально)
make up      # Запустити сервіси
```

**✅ Перевірка:** Перевірте статус сервісів:
```bash
make ps
```

Всі сервіси мають бути `healthy` (особливо `city-searcher-loki`).

### 6.2 Запустіть ваш додаток

```bash
make air
```

або

```bash
go run cmd/api/main.go
```

**✅ Перевірка:** У консолі ви повинні побачити текстові логи:
```
time=2026-01-20T... level=INFO msg="Starting application" app=city-searcher env=dev version=v1.0.0
time=2026-01-20T... level=INFO msg="Successfully connected to database" app=city-searcher env=dev
time=2026-01-20T... level=INFO msg="Server listening" app=city-searcher env=dev port=8080
```

### 6.3 Викличте тестові endpoints

Відкрийте новий термінал:

```bash
# Health check
curl http://localhost:8080/health

# Тест різних рівнів логування
curl http://localhost:8080/test-logs

# Тест пошуку
curl "http://localhost:8080/api/search?q=Kyiv"
```

**✅ Перевірка:**
- Ви побачите логи в консолі
- HTTP статус 200
- JSON відповіді від endpoints

---

## Крок 7: Перегляньте логи в Grafana

### 7.1 Відкрийте Grafana

```bash
make grafana-open
```

або відкрийте в браузері: **http://localhost:3000**

**Логін:** `admin`
**Пароль:** `admin`

### 7.2 Перейдіть в Explore

1. В лівому меню натисніть **компас** (Explore)
2. Зверху оберіть data source: **Loki**

### 7.3 Базові LogQL запити

**Всі логи вашого додатку:**
```logql
{app="city-searcher"}
```

**Тільки помилки:**
```logql
{app="city-searcher"} | json | level="ERROR"
```

**HTTP запити:**
```logql
{app="city-searcher"} |= "HTTP request"
```

**Запити з конкретним методом:**
```logql
{app="city-searcher"} | json | method="GET"
```

**Пошукові запити:**
```logql
{app="city-searcher"} | json | operation="city_search"
```

**Помилки за останні 5 хвилин (графік):**
```logql
sum(rate({app="city-searcher"} | json | level="ERROR" [5m]))
```

### 7.4 Фільтрація за полями

Loki тепер підтримує structured metadata! Ви можете фільтрувати за будь-яким полем:

```logql
{app="city-searcher"}
  | json
  | path="/api/search"
  | status >= 400
```

**✅ Перевірка:** Ви повинні бачити всі ваші логи з повним контекстом!

---

## Крок 8: Створіть Dashboard в Grafana

### 8.1 Створіть новий Dashboard

1. Ліва панель → **Dashboards** → **New** → **New Dashboard**
2. Натисніть **Add visualization**

### 8.2 Панель 1: Application Logs

1. Data source: **Loki**
2. Query:
   ```logql
   {app="city-searcher", env="dev"}
   ```
3. Visualization: **Logs**
4. Title: "Application Logs"
5. Options:
   - Enable wrapping
   - Show time
   - Order: Newest first
6. **Apply**

### 8.3 Панель 2: Error Rate

1. **Add** → **Visualization**
2. Data source: **Loki**
3. Query:
   ```logql
   sum(rate({app="city-searcher"} | json | level="ERROR" [5m])) by (app)
   ```
4. Visualization: **Time series**
5. Title: "Error Rate (per 5min)"
6. Panel options:
   - Unit: errors/sec
   - Min: 0
7. **Apply**

### 8.4 Панель 3: HTTP Status Codes

1. **Add** → **Visualization**
2. Data source: **Loki**
3. Query:
   ```logql
   sum(rate({app="city-searcher"} |= "HTTP request" | json [5m])) by (status)
   ```
4. Visualization: **Pie chart** або **Bar gauge**
5. Title: "HTTP Status Distribution"
6. **Apply**

### 8.5 Панель 4: Response Time (P95)

1. **Add** → **Visualization**
2. Data source: **Loki**
3. Query:
   ```logql
   quantile_over_time(0.95,
     {app="city-searcher"} |= "HTTP request"
     | json
     | unwrap duration_ms [5m]
   ) by (path)
   ```
4. Visualization: **Time series**
5. Title: "P95 Response Time by Path"
6. Unit: milliseconds (ms)
7. **Apply**

### 8.6 Збережіть Dashboard

1. Натисніть **Save** (іконка дискети зверху справа)
2. Назва: "City Searcher - Application Monitoring"
3. Folder: "City Searcher"
4. **Save**

---

## 🎯 Практичні завдання для закріплення

### Завдання 1: Додайте structured logging для DB операцій

Створіть функцію-хелпер для логування DB запитів:

```go
func logDBQuery(logger *slog.Logger, query string, duration time.Duration, err error) {
	if err != nil {
		logger.Error("Database query failed",
			"query", query,
			"duration_ms", duration.Milliseconds(),
			"error", err,
		)
	} else {
		logger.Debug("Database query executed",
			"query", query,
			"duration_ms", duration.Milliseconds(),
		)
	}
}

// Використання:
start := time.Now()
result, err := db.Query("SELECT * FROM cities WHERE name = ?", cityName)
logDBQuery(appLogger, "cities.findByName", time.Since(start), err)
```

### Завдання 2: Додайте context з user ID

Створіть middleware для додавання user ID в контекст:

```go
// Middleware
app.Use(func(c fiber.Ctx) error {
	userID := c.Get("X-User-ID") // або з JWT token
	if userID != "" {
		// Створюємо logger з user_id для цього запиту
		requestLogger := appLogger.With("user_id", userID)
		c.Locals("logger", requestLogger)
	}
	return c.Next()
})

// В handler:
app.Get("/profile", func(c fiber.Ctx) error {
	logger := c.Locals("logger").(*slog.Logger)
	if logger == nil {
		logger = appLogger // fallback
	}

	logger.Info("User profile accessed")
	return c.JSON(fiber.Map{"profile": "data"})
})
```

Знайдіть логи конкретного користувача в Grafana:
```logql
{app="city-searcher"} | json | user_id="123"
```

### Завдання 3: Створіть Alert для високого error rate

1. В Grafana → **Alerting** → **Alert rules** → **New alert rule**
2. Query:
   ```logql
   sum(rate({app="city-searcher"} | json | level="ERROR" [5m])) > 1
   ```
3. Condition: `WHEN last() OF A IS ABOVE 1`
4. Evaluate every: `1m`
5. For: `5m`
6. Alert details:
   - Name: `City Searcher - High Error Rate`
   - Summary: `Error rate is above 1 error/sec`
7. **Save**

---

## 🎓 Важливі концепції Loki

### Labels vs Structured Metadata

**Labels (низька кардинальність):**
- Індексуються в Loki
- Швидкий пошук
- Використовуйте для: app, env, level, service
- Приклад: `{app="city-searcher", env="dev"}`

**Structured Metadata (висока кардинальність):**
- НЕ індексуються, але доступні для пошуку
- Використовуйте для: user_id, trace_id, request_id, email
- Приклад: `| json | user_id="12345"`

**Правило:** Якщо поле може мати тисячі унікальних значень - це structured metadata, не label!

### Рівні логування

```go
slog.Debug()  // Детальна інформація для debugging
slog.Info()   // Загальна інформація про виконання
slog.Warn()   // Попередження про потенційні проблеми
slog.Error()  // Помилки, які потребують уваги
```

**Best practice:** У production ставте `LOG_LEVEL=info`, а `debug` тільки для розробки.

---

## 🐛 Troubleshooting (Вирішення проблем)

### Проблема: Логи не з'являються в Grafana

**Рішення:**

1. Перевірте, чи Loki запущений і здоровий:
   ```bash
   make ps
   docker logs city-searcher-loki
   curl http://localhost:3100/ready
   ```
   Має повернути: `ready`

2. Перевірте, чи додаток може відправити логи:
   ```bash
   curl -X POST http://localhost:3100/loki/api/v1/push \
     -H "Content-Type: application/json" \
     -d '{"streams": [{"stream": {"app": "test"}, "values": [["'$(date +%s)000000000'", "test message"]]}]}'
   ```

3. Перевірте URL в .env:
   ```env
   LOKI_URL=http://localhost:3100/loki/api/v1/push
   ```

4. Додайте debug logging в logger.go:
   ```go
   lokiClient, err := loki.New(lokiConfig)
   if err != nil {
       return nil, fmt.Errorf("loki client error: %w", err)
   }
   fmt.Println("✅ Loki client created successfully")
   ```

### Проблема: "connection refused" при запуску додатку

**Рішення:**

Loki ще не готовий. Почекайте 5-10 секунд після `make up`:

```bash
make up
sleep 10
make air
```

Або додайте retry логіку:

```go
func NewLoggerWithRetry(cfg Config, maxRetries int) (*Logger, error) {
	var logger *Logger
	var err error

	for i := 0; i < maxRetries; i++ {
		logger, err = NewLogger(cfg)
		if err == nil {
			return logger, nil
		}
		log.Printf("Failed to connect to Loki, retry %d/%d: %v", i+1, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, err)
}
```

### Проблема: Логи в консолі, але не в Loki

**Рішення:**

Переконайтесь, що викликали `appLogger.Close()` в defer:

```go
func main() {
	appLogger, err := logger.NewLogger(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer appLogger.Close() // ⬅️ Це критично важливо!

	// ...
}
```

`Close()` флашить всі буферизовані логи в Loki.

### Проблема: Занадто багато логів / дорого

**Рішення:**

1. Підвищте LOG_LEVEL до `info` або `warn` в production
2. Фільтруйте непотрібні HTTP запити:
   ```go
   if c.Path() == "/health" {
       return c.Next() // Не логуємо health checks
   }
   ```

3. Налаштуйте sampling (логувати кожен N-ий запит):
   ```go
   if rand.Intn(100) < 10 { // 10% запитів
       appLogger.Info("HTTP request", ...)
   }
   ```

---

## 📚 Додаткові ресурси

- **Loki Documentation**: https://grafana.com/docs/loki/latest/
- **LogQL Syntax**: https://grafana.com/docs/loki/latest/query/
- **Go slog Package**: https://pkg.go.dev/log/slog
- **slog-loki GitHub**: https://github.com/samber/slog-loki
- **Best Practices**: https://grafana.com/blog/2020/08/27/the-concise-guide-to-labels-in-loki/

---

## ✅ Чеклист: Що ви навчились

- [ ] Встановлювати сучасні Go залежності для логування
- [ ] Використовувати вбудований `log/slog` для structured logging
- [ ] Інтегрувати `slog-loki` handler для автоматичної відправки логів
- [ ] Налаштовувати конфігурацію через .env файли
- [ ] Додавати structured логи з контекстом (key-value pairs)
- [ ] Розуміти різницю між labels та structured metadata
- [ ] Писати LogQL запити для пошуку логів
- [ ] Створювати Dashboards з візуалізацією метрик з логів
- [ ] Налаштовувати Alert rules для моніторингу

---

## 🎓 Наступні кроки

1. ✅ **Додайте логування для всіх критичних операцій**
   - DB queries
   - External API calls
   - Business logic errors

2. ✅ **Створіть декілька Dashboards**
   - Application health overview
   - Error tracking
   - Performance metrics
   - Business metrics

3. ✅ **Налаштуйте Alerts**
   - High error rate
   - Slow requests (P95 > 1s)
   - Application down

4. 🚀 **Advanced topics**
   - Інтеграція з OpenTelemetry (distributed tracing)
   - Correlation між логами, метриками та трейсами
   - Log sampling для high-traffic додатків
   - Multi-tenancy в Loki

**Успіхів у навчанні! 🚀**

---

## 🆚 Що змінилось у версії 2.0

| Старий підхід (v1) | Новий підхід (v2) |
|-------------------|-------------------|
| Custom logger wrapper | Стандартний `log/slog` |
| `grafana/loki-client-go` напряму | `samber/slog-loki` handler |
| Ручна відправка кожного лога | Автоматична відправка через handler |
| ~200 рядків коду в logger.go | ~100 рядків коду |
| Складніше підтримувати | Простіше і зрозуміліше |
| Немає structured metadata | Повна підтримка structured metadata |

**Рекомендація:** Використовуйте версію 2.0 для нових проєктів!

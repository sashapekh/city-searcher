# 📝 Покроковий гайд: Підключення логів в Loki

Цей гайд допоможе вам навчитися підключати логування в Loki для вашого Go додатку.

---

## 📚 Що ви навчитеся робити:

1. Встановлювати бібліотеки для логування
2. Налаштовувати логер (slog - стандартний Go logger)
3. Відправляти логи в Loki
4. Додавати структуровані логи з контекстом
5. Тестувати та перевіряти логи в Grafana

---

## Крок 1: Встановіть необхідні залежності

### 1.1 Відкрийте термінал і перейдіть в директорію проєкту

```bash
cd /home/sashapekh/projects/golang/city-searcher
```

### 1.2 Встановіть бібліотеку для відправки логів в Loki

```bash
go get github.com/grafana/loki-client-go/loki
go get github.com/go-kit/log
```

### 1.3 Оновіть залежності

```bash
go mod tidy
```

**✅ Перевірка:** Запустіть `cat go.mod` і переконайтеся, що там є:
```
github.com/grafana/loki-client-go v0.0.0-...
github.com/go-kit/log v0.2.1
```

---

## Крок 2: Створіть пакет для логування

### 2.1 Створіть директорію для логера

```bash
mkdir -p internal/logger
```

### 2.2 Створіть файл `internal/logger/logger.go`

**Що робить цей файл:**
- Ініціалізує логер
- Підключається до Loki
- Налаштовує формат логів
- Додає мітки (labels) для фільтрації логів

**Створіть файл і додайте наступний код:**

```go
package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/go-kit/log"
	"github.com/grafana/loki-client-go/loki"
	"github.com/prometheus/common/model"
)

// Logger обгортка для slog з підтримкою Loki
type Logger struct {
	*slog.Logger
	lokiClient *loki.Client
}

// Config конфігурація для логера
type Config struct {
	LokiURL     string // URL Loki сервера (наприклад: http://localhost:3100/loki/api/v1/push)
	AppName     string // Назва додатку (для міток)
	Environment string // Середовище (dev, prod)
	Level       string // Рівень логування (debug, info, warn, error)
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

	// Крок 2: Створюємо Loki клієнт
	lokiConfig := loki.Config{
		URL:       cfg.LokiURL,
		BatchWait: 1 * time.Second,      // Чекаємо 1 секунду перед відправкою батчу
		BatchSize: 100 * 1024,            // Розмір батчу 100KB
		Timeout:   10 * time.Second,      // Таймаут на запит
		BackoffConfig: loki.BackoffConfig{ // Налаштування повторних спроб
			MinBackoff: 500 * time.Millisecond,
			MaxBackoff: 5 * time.Minute,
			MaxRetries: 10,
		},
		ExternalLabels: model.LabelSet{
			"app": model.LabelValue(cfg.AppName),
			"env": model.LabelValue(cfg.Environment),
		},
	}

	// Створюємо базовий logger для Loki клієнта
	goKitLogger := log.NewLogfmtLogger(log.NewSyncWriter(os.Stderr))

	// Ініціалізуємо Loki клієнт
	lokiClient, err := loki.New(lokiConfig, goKitLogger)
	if err != nil {
		return nil, fmt.Errorf("failed to create loki client: %w", err)
	}

	// Крок 3: Створюємо slog handler (JSON формат)
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		AddSource: true, // Додаємо інформацію про файл і рядок коду
	})

	// Створюємо slog logger
	slogLogger := slog.New(handler)

	return &Logger{
		Logger:     slogLogger,
		lokiClient: lokiClient,
	}, nil
}

// Close закриває з'єднання з Loki
func (l *Logger) Close() {
	if l.lokiClient != nil {
		l.lokiClient.Stop()
	}
}

// LogToLoki відправляє лог в Loki з додатковими мітками
func (l *Logger) LogToLoki(level, message string, labels map[string]string) {
	if l.lokiClient == nil {
		return
	}

	// Конвертуємо labels в Loki формат
	lokiLabels := model.LabelSet{}
	for k, v := range labels {
		lokiLabels[model.LabelName(k)] = model.LabelValue(v)
	}

	// Відправляємо лог в Loki
	err := l.lokiClient.Handle(
		lokiLabels,
		time.Now(),
		message,
	)
	if err != nil {
		// Якщо помилка - виводимо в stderr, але не падаємо
		fmt.Fprintf(os.Stderr, "failed to send log to loki: %v\n", err)
	}
}

// InfoWithLoki логує info повідомлення і відправляє в Loki
func (l *Logger) InfoWithLoki(ctx context.Context, message string, args ...any) {
	l.Info(message, args...)

	// Збираємо labels з args
	labels := extractLabelsFromArgs(args...)
	l.LogToLoki("info", message, labels)
}

// ErrorWithLoki логує error повідомлення і відправляє в Loki
func (l *Logger) ErrorWithLoki(ctx context.Context, message string, args ...any) {
	l.Error(message, args...)

	labels := extractLabelsFromArgs(args...)
	labels["level"] = "error"
	l.LogToLoki("error", message, labels)
}

// DebugWithLoki логує debug повідомлення і відправляє в Loki
func (l *Logger) DebugWithLoki(ctx context.Context, message string, args ...any) {
	l.Debug(message, args...)

	labels := extractLabelsFromArgs(args...)
	l.LogToLoki("debug", message, labels)
}

// WarnWithLoki логує warn повідомлення і відправляє в Loki
func (l *Logger) WarnWithLoki(ctx context.Context, message string, args ...any) {
	l.Warn(message, args...)

	labels := extractLabelsFromArgs(args...)
	labels["level"] = "warn"
	l.LogToLoki("warn", message, labels)
}

// extractLabelsFromArgs витягує string labels з slog args
func extractLabelsFromArgs(args ...any) map[string]string {
	labels := make(map[string]string)

	for i := 0; i < len(args)-1; i += 2 {
		if key, ok := args[i].(string); ok {
			if val, ok := args[i+1].(string); ok {
				labels[key] = val
			}
		}
	}

	return labels
}
```

**📝 Що робить цей код:**
- `NewLogger()` - створює логер з підключенням до Loki
- `InfoWithLoki()`, `ErrorWithLoki()` - логують повідомлення і відправляють в Loki
- `Close()` - коректно закриває з'єднання при завершенні програми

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
- `LOKI_URL` - адреса Loki сервера (якщо запускаєте через Docker - використовуйте localhost)
- `APP_NAME` - назва вашого додатку (буде використовуватись як мітка в логах)
- `ENVIRONMENT` - середовище (dev, staging, prod)
- `LOG_LEVEL` - рівень логування (debug, info, warn, error)

---

## Крок 4: Оновіть конфігурацію додатку

### 4.1 Відкрийте файл `internal/config/config.go`

Перевірте, чи там є структура для конфігурації. Якщо немає - створіть її.

### 4.2 Додайте поля для Loki конфігурації

**Знайдіть або створіть структуру Config і додайте:**

```go
type Config struct {
	// ... інші поля ...

	// Loki configuration
	LokiURL     string
	AppName     string
	Environment string
	LogLevel    string
}
```

### 4.3 Оновіть функцію `LoadConfig()` для читання змінних з .env

```go
func LoadConfig() *Config {
	return &Config{
		// ... інші поля ...

		// Loki config
		LokiURL:     getEnv("LOKI_URL", "http://localhost:3100/loki/api/v1/push"),
		AppName:     getEnv("APP_NAME", "city-searcher"),
		Environment: getEnv("ENVIRONMENT", "dev"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

// Допоміжна функція для читання env змінних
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
import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"github.com/sashapekh/city-searcher/internal/config"
	"github.com/sashapekh/city-searcher/internal/logger"
	"github.com/sashapekh/city-searcher/internal/infrastructure/postres"

	// Для читання .env файлу
	_ "github.com/joho/godotenv/autoload"
)
```

### 5.3 Встановіть godotenv для автоматичного читання .env:

```bash
go get github.com/joho/godotenv
```

### 5.4 Оновіть функцію `main()`:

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
	appLogger.InfoWithLoki(nil, "Starting application",
		"app", cfg.AppName,
		"env", cfg.Environment,
	)

	// Крок 3: Підключаємось до БД
	_, err = postres.NewGorm(cfg.PostresConfig)
	if err != nil {
		appLogger.ErrorWithLoki(nil, "Failed to connect to database",
			"error", err.Error(),
		)
		log.Fatal(err)
	}

	appLogger.InfoWithLoki(nil, "Successfully connected to database")

	// Крок 4: Створюємо Fiber додаток
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			// Логуємо помилки
			appLogger.ErrorWithLoki(c.Context(), "HTTP error",
				"status", fmt.Sprintf("%d", code),
				"error", err.Error(),
				"path", c.Path(),
				"method", c.Method(),
			)

			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Крок 5: Додаємо middleware для логування кожного запиту
	app.Use(func(c fiber.Ctx) error {
		start := time.Now()

		// Виконуємо запит
		err := c.Next()

		// Логуємо запит
		appLogger.InfoWithLoki(c.Context(), "HTTP request",
			"method", c.Method(),
			"path", c.Path(),
			"status", fmt.Sprintf("%d", c.Response().StatusCode()),
			"duration_ms", fmt.Sprintf("%d", time.Since(start).Milliseconds()),
			"ip", c.IP(),
		)

		return err
	})

	// Крок 6: Додаємо тестовий endpoint
	app.Get("/health", func(c fiber.Ctx) error {
		appLogger.InfoWithLoki(c.Context(), "Health check called")
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    cfg.AppName,
		})
	})

	app.Get("/test-logs", func(c fiber.Ctx) error {
		// Тестуємо різні рівні логування
		appLogger.DebugWithLoki(c.Context(), "This is a debug message",
			"endpoint", "/test-logs",
		)

		appLogger.InfoWithLoki(c.Context(), "This is an info message",
			"endpoint", "/test-logs",
		)

		appLogger.WarnWithLoki(c.Context(), "This is a warning message",
			"endpoint", "/test-logs",
		)

		appLogger.ErrorWithLoki(c.Context(), "This is an error message (test)",
			"endpoint", "/test-logs",
		)

		return c.JSON(fiber.Map{
			"message": "Logs sent! Check Grafana",
		})
	})

	// Крок 7: Graceful shutdown
	go func() {
		if err := app.Listen(":8080"); err != nil {
			appLogger.ErrorWithLoki(nil, "Failed to start server",
				"error", err.Error(),
			)
			log.Fatal(err)
		}
	}()

	appLogger.InfoWithLoki(nil, "Server started successfully",
		"port", "8080",
	)

	// Очікуємо сигнал для завершення
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.InfoWithLoki(nil, "Shutting down server...")

	if err := app.Shutdown(); err != nil {
		appLogger.ErrorWithLoki(nil, "Server shutdown error",
			"error", err.Error(),
		)
	}

	appLogger.InfoWithLoki(nil, "Server stopped")
}
```

---

## Крок 6: Тестуємо логування

### 6.1 Запустіть Docker сервіси

```bash
make up
```

**✅ Перевірка:** Перевірте, що всі сервіси запущені:
```bash
make ps
```

Ви повинні побачити:
- city-searcher-postgres (healthy)
- city-searcher-loki (healthy)
- city-searcher-grafana (healthy)
- city-searcher-prometheus (healthy)

### 6.2 Запустіть ваш додаток

```bash
make air
```

або

```bash
go run cmd/api/main.go
```

**✅ Перевірка:** У консолі ви повинні побачити JSON логи:
```json
{"time":"2024-01-20T...", "level":"INFO", "msg":"Starting application", "app":"city-searcher"}
{"time":"2024-01-20T...", "level":"INFO", "msg":"Server started successfully", "port":"8080"}
```

### 6.3 Викличте тестовий endpoint

Відкрийте новий термінал і виконайте:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/test-logs
```

**✅ Перевірка:** Ви повинні побачити логи в консолі вашого додатку.

---

## Крок 7: Перегляньте логи в Grafana

### 7.1 Відкрийте Grafana

```bash
make grafana-open
```

або відкрийте в браузері: http://localhost:3000

**Логін:** `admin`
**Пароль:** `admin`

### 7.2 Перейдіть в Explore

1. В лівому меню натисніть на **компас** (Explore)
2. Зверху оберіть data source: **Loki**

### 7.3 Напишіть LogQL запит

В полі запиту введіть:

```logql
{app="city-searcher"}
```

Натисніть **Run query** (або Ctrl+Enter)

**✅ Перевірка:** Ви повинні побачити ваші логи!

### 7.4 Спробуйте інші запити

**Тільки помилки:**
```logql
{app="city-searcher"} |= "error"
```

**HTTP запити:**
```logql
{app="city-searcher"} |= "HTTP request"
```

**З фільтром по методу:**
```logql
{app="city-searcher"} | json | method="GET"
```

**Помилки за останні 5 хвилин:**
```logql
rate({app="city-searcher", level="error"}[5m])
```

---

## Крок 8: Створіть Dashboard для логів

### 8.1 В Grafana перейдіть в Dashboards

1. Ліва панель → **Dashboards**
2. Натисніть **New** → **New Dashboard**
3. Натисніть **Add visualization**

### 8.2 Налаштуйте перший панель

1. Data source: **Loki**
2. Query:
   ```logql
   {app="city-searcher"}
   ```
3. Visualization type: **Logs**
4. Title: "Application Logs"
5. Натисніть **Apply**

### 8.3 Додайте панель для error rate

1. **Add** → **Visualization**
2. Data source: **Loki**
3. Query:
   ```logql
   sum(rate({app="city-searcher"} |= "error" [5m]))
   ```
4. Visualization type: **Time series**
5. Title: "Error Rate"
6. Натисніть **Apply**

### 8.4 Збережіть Dashboard

1. Натисніть **Save** (іконка дискети зверху справа)
2. Назва: "City Searcher Logs"
3. Натисніть **Save**

---

## 🎯 Практичні завдання для закріплення

### Завдання 1: Додайте логування для нового endpoint

Створіть новий endpoint `/api/search` і додайте логування:

```go
app.Get("/api/search", func(c fiber.Ctx) error {
	query := c.Query("q")

	appLogger.InfoWithLoki(c.Context(), "Search request received",
		"query", query,
		"user_agent", c.Get("User-Agent"),
	)

	// Ваша логіка пошуку...

	return c.JSON(fiber.Map{
		"query": query,
		"results": []string{},
	})
})
```

Викличте його: `curl "http://localhost:8080/api/search?q=Kyiv"`

Перевірте логи в Grafana: `{app="city-searcher"} |= "Search request"`

### Завдання 2: Додайте structured логування з помилкою

Додайте обробку помилок з детальним логуванням:

```go
app.Post("/api/data", func(c fiber.Ctx) error {
	var data map[string]interface{}

	if err := c.BodyParser(&data); err != nil {
		appLogger.ErrorWithLoki(c.Context(), "Failed to parse request body",
			"error", err.Error(),
			"path", c.Path(),
			"body", string(c.Body()),
		)
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	return c.JSON(fiber.Map{"status": "ok"})
})
```

### Завдання 3: Створіть Alert в Grafana

1. В Grafana перейдіть **Alerting** → **Alert rules**
2. Натисніть **New alert rule**
3. Query:
   ```logql
   sum(rate({app="city-searcher", level="error"}[5m])) > 0.1
   ```
4. Condition: `WHEN last() OF A IS ABOVE 0.1`
5. Alert details:
   - Name: "High Error Rate"
   - Folder: "City Searcher"
6. Збережіть

---

## 🐛 Troubleshooting (Вирішення проблем)

### Проблема: Логи не з'являються в Grafana

**Рішення:**

1. Перевірте, чи Loki запущений:
   ```bash
   make ps
   docker logs city-searcher-loki
   ```

2. Перевірте URL в .env файлі:
   ```env
   LOKI_URL=http://localhost:3100/loki/api/v1/push
   ```

3. Перевірте, чи додаток може з'єднатись з Loki:
   ```bash
   curl http://localhost:3100/ready
   ```
   Повинно повернути: `ready`

### Проблема: "Failed to create loki client"

**Рішення:**

1. Запустіть Loki:
   ```bash
   make up
   ```

2. Перевірте в логах додатку точну помилку

3. Спробуйте змінити `BatchWait` на більше значення в `logger.go`:
   ```go
   BatchWait: 5 * time.Second,
   ```

### Проблема: Логи показуються з затримкою

**Рішення:**

Це нормально! Loki батчує логи для ефективності. Можна зменшити `BatchWait`:

```go
BatchWait: 500 * time.Millisecond, // Було 1 second
```

### Проблема: Не можу знайти логи в Grafana

**Рішення:**

1. Перевірте часовий проміжок (зверху справа) - поставте "Last 15 minutes"
2. Використайте простий запит: `{app="city-searcher"}`
3. Перевірте мітки (labels) - можливо app називається інакше

---

## 📚 Додаткові ресурси для навчання

1. **Loki Documentation**: https://grafana.com/docs/loki/latest/
2. **LogQL Syntax**: https://grafana.com/docs/loki/latest/logql/
3. **Go slog Package**: https://pkg.go.dev/log/slog
4. **Grafana Tutorials**: https://grafana.com/tutorials/

---

## ✅ Чеклист: Що ви навчились

- [ ] Встановлювати Go залежності для логування
- [ ] Створювати logger пакет з Loki інтеграцією
- [ ] Налаштовувати конфігурацію через .env файли
- [ ] Інтегрувати логер в Fiber додаток
- [ ] Додавати structured логи з контекстом
- [ ] Писати LogQL запити в Grafana
- [ ] Створювати Dashboards для моніторингу логів
- [ ] Налаштовувати Alert rules

---

## 🎓 Наступні кроки

Після того, як ви пройшли цей гайд:

1. Додайте логування для всіх ваших endpoints
2. Створіть кілька dashboards для різних частин системи
3. Налаштуйте alerts для критичних помилок
4. Вивчіть advanced LogQL (aggregations, filters)
5. Інтегруйте логи з distributed tracing (наприклад, Jaeger)

**Успіхів у навчанні! 🚀**

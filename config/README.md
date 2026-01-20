# Monitoring Stack Configuration

Цей проєкт використовує стек моніторингу: **Prometheus** (метрики), **Loki** (логи), та **Grafana** (візуалізація).

## Сервіси

### Prometheus (метрики)
- **URL**: http://localhost:9090
- **Призначення**: Збір та зберігання метрик
- **Конфігурація**: `config/prometheus/prometheus.yml`

### Loki (логи)
- **URL**: http://localhost:3100
- **Призначення**: Збір та зберігання логів
- **Конфігурація**: `config/loki/loki-config.yml`

### Grafana (візуалізація)
- **URL**: http://localhost:3000
- **Логін**: `admin`
- **Пароль**: `admin`
- **Призначення**: Візуалізація метрик та логів

## Швидкий старт

```bash
# Запустити всі сервіси
make up

# Відкрити Grafana в браузері
make grafana-open

# Відкрити Prometheus в браузері
make prometheus-open

# Переглянути логи
make grafana-logs
make prometheus-logs
make loki-logs
```

## Інтеграція з Go додатком

### 1. Додати Prometheus метрики

```bash
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp
```

**Приклад коду** (`cmd/api/main.go`):

```go
import (
    "github.com/gofiber/fiber/v3"
    "github.com/gofiber/adaptor/v3"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    // Метрики для бізнес-логіки
    searchCounter = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "city_search_requests_total",
            Help: "Total number of city search requests",
        },
        []string{"status"},
    )

    searchDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "city_search_duration_seconds",
            Help: "Duration of city search requests",
            Buckets: prometheus.DefBuckets,
        },
        []string{"status"},
    )
)

func init() {
    prometheus.MustRegister(searchCounter)
    prometheus.MustRegister(searchDuration)
}

func main() {
    app := fiber.New()

    // Prometheus metrics endpoint
    app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

    // Ваші роути...
    app.Get("/search", func(c *fiber.Ctx) error {
        timer := prometheus.NewTimer(searchDuration.WithLabelValues("success"))
        defer timer.ObserveDuration()

        // Ваша логіка пошуку
        searchCounter.WithLabelValues("success").Inc()

        return c.JSON(fiber.Map{"status": "ok"})
    })

    app.Listen(":8080")
}
```

### 2. Додати логування в Loki

```bash
go get github.com/grafana/loki-client-go/loki
# або використовуйте logrus/zap з Loki hook
```

**Приклад з logrus**:

```go
import (
    "github.com/sirupsen/logrus"
    loki "github.com/yukitsune/lokirus"
)

func setupLogging() {
    log := logrus.New()

    // Loki hook
    lokiHook := loki.NewLokiHookWithOpts(
        loki.NewLokiClient("http://localhost:3100"),
        loki.WithLevelTag(),
        loki.WithStaticLabels(map[string]string{
            "app": "city-searcher",
            "env": "dev",
        }),
    )

    log.AddHook(lokiHook)
    log.SetFormatter(&logrus.JSONFormatter{})

    // Використання
    log.WithFields(logrus.Fields{
        "user_id": 123,
        "query": "Kyiv",
    }).Info("City search performed")
}
```

## Grafana Dashboards

Після першого запуску Grafana:

1. Відкрийте http://localhost:3000
2. Логін: `admin` / Пароль: `admin`
3. Data sources вже налаштовані автоматично:
   - **Prometheus**: для метрик
   - **Loki**: для логів

### Створення Dashboard

1. Перейдіть в **Dashboards** → **New** → **New Dashboard**
2. Додайте панель для метрик:
   - Query: `rate(city_search_requests_total[5m])`
   - Visualization: Graph/Time series
3. Додайте панель для логів:
   - Data source: Loki
   - Query: `{app="city-searcher"}`

### Рекомендовані метрики для моніторингу

```promql
# Кількість запитів на секунду
rate(city_search_requests_total[5m])

# Середній час відповіді
rate(city_search_duration_seconds_sum[5m]) / rate(city_search_duration_seconds_count[5m])

# P95 latency
histogram_quantile(0.95, rate(city_search_duration_seconds_bucket[5m]))

# Error rate
rate(city_search_requests_total{status="error"}[5m])
```

### LogQL запити для Loki

```logql
# Всі логи додатку
{app="city-searcher"}

# Логи з помилками
{app="city-searcher"} |= "error"

# Логи конкретного користувача
{app="city-searcher"} | json | user_id="123"

# Підрахунок помилок за 5 хвилин
rate({app="city-searcher"} |= "error" [5m])
```

## Налаштування Alert

### Prometheus Alert Rules

Створіть файл `config/prometheus/alerts/city-searcher.yml`:

```yaml
groups:
  - name: city-searcher
    interval: 30s
    rules:
      - alert: HighErrorRate
        expr: rate(city_search_requests_total{status="error"}[5m]) > 0.1
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value }} errors per second"

      - alert: SlowSearches
        expr: histogram_quantile(0.95, rate(city_search_duration_seconds_bucket[5m])) > 1
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Slow search queries detected"
          description: "P95 latency is {{ $value }}s"
```

Не забудьте розкоментувати в `prometheus.yml`:
```yaml
rule_files:
  - "alerts/*.yml"
```

## Retention Policies

- **Prometheus**: 15 днів (можна змінити через `--storage.tsdb.retention.time`)
- **Loki**: 31 день (налаштовано в `loki-config.yml`)

## Troubleshooting

### Prometheus не збирає метрики з додатку

Перевірте:
1. Додаток слухає на порту 8080
2. Endpoint `/metrics` доступний
3. У конфігурації Prometheus використовується `host.docker.internal:8080`

### Loki не отримує логи

Перевірте:
1. URL Loki: `http://localhost:3100`
2. Логи відправляються в правильному форматі
3. Перегляньте логи Loki: `make loki-logs`

### Grafana не показує data sources

Перевірте:
1. Сервіси Prometheus та Loki запущені: `make ps`
2. Конфігурація в `config/grafana/provisioning/datasources/`
3. Перезапустіть Grafana: `docker-compose restart grafana`

## Корисні посилання

- [Prometheus Documentation](https://prometheus.io/docs/)
- [Loki Documentation](https://grafana.com/docs/loki/latest/)
- [Grafana Documentation](https://grafana.com/docs/grafana/latest/)
- [PromQL Guide](https://prometheus.io/docs/prometheus/latest/querying/basics/)
- [LogQL Guide](https://grafana.com/docs/loki/latest/logql/)

package config

type LoggerConfig struct {
	LokiURL     string
	AppName     string
	Environment string
	Level       string
}

func NewLoggerConfig() LoggerConfig {
	return LoggerConfig{
		LokiURL:     getEnv("LOKI_URL", "http://localhost:3100/loki/api/v1/push"),
		AppName:     getEnv("APP_NAME", "city-searcher"),
		Environment: getEnv("ENVIRONMENT", "dev"),
		Level:       getEnv("LOG_LEVEL", "debug"),
	}
}

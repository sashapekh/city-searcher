package config

type Config struct {
	RedisConfig
	ElasticConfig
	PostresConfig
	LoggerConfig
}

func LoadConfig() Config {
	return Config{
		RedisConfig:   NewRedisConfig(),
		ElasticConfig: NewElasticConfig(),
		PostresConfig: NewPostresConfig(),
		LoggerConfig:  NewLoggerConfig(),
	}
}

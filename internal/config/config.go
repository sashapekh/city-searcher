package config

type Config struct {
	RedisConfig
	ElasticConfig
	PostresConfig
}

func LoadConfig() Config {
	return Config{
		RedisConfig:   NewRedisConfig(),
		ElasticConfig: NewElasticConfig(),
		PostresConfig: NewPostresConfig(),
	}
}

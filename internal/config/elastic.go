package config

type ElasticConfig struct {
	URL      string
	Username string
	Password string
	Index    string
}

func NewElasticConfig() ElasticConfig {
	return ElasticConfig{
		URL:      getEnv("ES_URL", "http://localhost:9200"),
		Username: getEnv("ES_USER", ""),
		Password: getEnv("ES_PASSWORD", ""),
		Index:    getEnv("ES_INDEX", "default"),
	}
}

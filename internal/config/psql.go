package config

import "fmt"

type PostresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func NewPostresConfig() PostresConfig {
	return PostresConfig{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "cityuser"),
		Password: getEnv("DB_PASSWORD", "citypass"),
		DBName:   getEnv("DB_NAME", "citydb"),
		SSLMode:  getEnv("DB_SSL", "disable"),
	}
}

func (c PostresConfig) DNS() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

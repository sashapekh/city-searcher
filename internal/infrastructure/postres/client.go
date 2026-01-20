package postres

import (
	"github.com/sashapekh/city-searcher/internal/config"
	postres_driver "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewGorm(cfg config.PostresConfig) (*gorm.DB, error) {
	dns := cfg.DNS()

	return gorm.Open(
		postres_driver.Open(dns),
		&gorm.Config{},
	)
}

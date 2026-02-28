package repositories

import (
	"github.com/MarcelArt/aimas/models"
	"gorm.io/gorm"
)

const goldPricePageQuery = "select * from gold_prices"

type IGoldPriceRepo interface {
	IBaseCrudRepo[models.GoldPrice, models.GoldPriceDTO, models.GoldPricePage]
	GetLatest() (models.GoldPrice, error)
}

type GoldPriceRepo struct {
	BaseCrudRepo[models.GoldPrice, models.GoldPriceDTO, models.GoldPricePage]
}

func NewGoldPriceRepo(db *gorm.DB) *GoldPriceRepo {
	return &GoldPriceRepo{
		BaseCrudRepo: BaseCrudRepo[models.GoldPrice, models.GoldPriceDTO, models.GoldPricePage]{
			db:        db,
			pageQuery: goldPricePageQuery,
		},
	}
}

func (r *GoldPriceRepo) GetLatest() (models.GoldPrice, error) {
	var goldPrice models.GoldPrice
	err := r.db.Order("created_at desc").First(&goldPrice).Error
	return goldPrice, err
}

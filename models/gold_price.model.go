package models

import (
	"github.com/MarcelArt/marcel-lib-pack/pkg/jsonb"
	"gorm.io/gorm"
)

const goldPriceTableName = "gold_prices"

type PriceMetadata struct {
	RetrievedAt string   `json:"retrievedAt"`
	Sources     []string `json:"sources"`
}

type GoldBuyPrice struct {
	Metadata PriceMetadata     `json:"metadata"`
	Antam    map[string]uint64 `json:"antam"`
	UBS      map[string]uint64 `json:"ubs"`
}

type GoldPrice struct {
	gorm.Model
	Buy     jsonb.JSONB[GoldBuyPrice] `json:"buy"`
	BuyBack jsonb.JSONB[GoldBuyPrice] `json:"buyBack"`
}

type GoldPriceDTO struct {
	DTO
	Buy     jsonb.JSONB[GoldBuyPrice] `json:"buy"`
	BuyBack jsonb.JSONB[GoldBuyPrice] `json:"buyBack"`
}

type GoldPricePage struct {
	ID      uint                      `gorm:"primarykey" json:"ID"`
	Buy     jsonb.JSONB[GoldBuyPrice] `json:"buy"`
	BuyBack jsonb.JSONB[GoldBuyPrice] `json:"buyBack"`
}

func (GoldPriceDTO) TableName() string {
	return goldPriceTableName
}

package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrStockNotPreheated = errors.New("stock not preheated")
	ErrOutOfStock        = errors.New("out of stock")
	ErrDuplicateOrder    = errors.New("duplicate order")
)

type Campaign struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Stock     int       `json:"stock"`
	Status    string    `json:"status"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Order struct {
	ID         int64     `json:"id"`
	OrderNo    string    `json:"order_no"`
	UserID     int64     `json:"user_id"`
	CampaignID int64     `json:"campaign_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SeckillResult struct {
	OrderNo string `json:"order_no"`
	Status  string `json:"status"`
}

type OrderMessage struct {
	OrderNo    string
	UserID     int64
	CampaignID int64
}

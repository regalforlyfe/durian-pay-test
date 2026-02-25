package entity

import "time"

type Payment struct {
	ID        int64     `json:"id"`
	Merchant  string    `json:"merchant"`
	Status    string    `json:"status"`
	Amount    string    `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

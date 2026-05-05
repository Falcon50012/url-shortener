package model

import "time"

type URL struct {
	ID        int64     `json:"id"`
	ShortCode string    `json:"short_code"`
	Original  string    `json:"original_url"`
	CreatedAt time.Time `json:"created_at"`
}

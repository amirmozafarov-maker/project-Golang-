package model

import "time"

// StoredGame - модель для хранения игры в хранилище
type StoredGame struct {
	ID        string    `json:"id"`
	Board     [3][3]int `json:"board"`
	Status    string    `json:"status"`
	Winner    int       `json:"winner"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

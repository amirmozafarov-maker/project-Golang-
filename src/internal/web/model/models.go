package model

// GameRequest - модель запроса от клиента (игровое поле пользователя)
type GameRequest struct {
	Board [3][3]int `json:"board"`
}

// GameResponse - модель ответа клиенту (игровое поле компьютера)
type GameResponse struct {
	ID     string    `json:"id"`
	Board  [3][3]int `json:"board"`
	Status string    `json:"status"`
	Winner int       `json:"winner"`
}

// ErrorResponse - модель ошибки
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

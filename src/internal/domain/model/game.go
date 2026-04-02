package model

type GameStatus string

const (
	StatusOngoing GameStatus = "ongoing"
	StatusWin     GameStatus = "win"
	StatusDraw    GameStatus = "draw"
)

// CurrentGame - модель текущей игры с UUID и игровым полем
type CurrentGame struct {
	ID     string     `json:"id"`
	Board  GameBoard  `json:"board"`
	Status GameStatus `json:"status"`
	Winner int        `json:"winner"`
}

// NewGame создаёт новую игру с указанным ID
func NewGame(id string) *CurrentGame {
	return &CurrentGame{
		ID:     id,
		Board:  NewBoard(),
		Status: StatusOngoing,
		Winner: 0,
	}
}

// UpdateGameState обновляет статус игры на основе текущей доски
func (g *CurrentGame) UpdateGameState() {
	winner := g.Board.CheckWinner()
	if winner != 0 {
		g.Status = StatusWin
		g.Winner = winner
		return
	}
	if g.Board.IsFull() {
		g.Status = StatusDraw
		g.Winner = 0
		return
	}
	g.Status = StatusOngoing
	g.Winner = 0
}

// IsFinished проверяет, закончена ли игра
func (g *CurrentGame) IsFinished() bool {
	return g.Status == StatusWin || g.Status == StatusDraw
}

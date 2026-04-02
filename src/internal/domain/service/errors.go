package service

import "errors"

var (
	ErrInvalidMove      = errors.New("invalid move")
	ErrCellOccupied     = errors.New("cell is already occupied")
	ErrGameAlreadyOver  = errors.New("game is already over")
	ErrInvalidBoard     = errors.New("invalid board state")
	ErrNoMovesAvailable = errors.New("no moves available")
	ErrInvalidPlayer    = errors.New("invalid player")
)

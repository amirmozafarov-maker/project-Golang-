package service

import "tic_tac_toe/internal/domain/model"

// Service - интерфейс сервиса с бизнес-логикой
type Service interface {
	GetNextMove(board model.GameBoard, computerPlayer int) (row, col int, err error)
	ValidateBoard(currentBoard, updatedBoard model.GameBoard) error
	CheckGameCompletion(board model.GameBoard) (isComplete bool, winner int, isDraw bool)
	MakeMove(board *model.GameBoard, row, col, player int) error
}

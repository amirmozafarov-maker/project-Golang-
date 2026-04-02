package service

import (
	"fmt"
	"math"

	"tic_tac_toe/internal/domain/model"
)

type serviceImpl struct{}

func NewService() Service {
	return &serviceImpl{}
}

func (s *serviceImpl) GetNextMove(board model.GameBoard, computerPlayer int) (row, col int, err error) {
	var humanPlayer int
	if computerPlayer == 2 {
		humanPlayer = 1
	} else {
		humanPlayer = 2
	}

	bestScore := int(math.Inf(-1))
	bestMove := [2]int{-1, -1}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[i][j] == 0 {
				board[i][j] = computerPlayer
				score := s.minimax(board, 0, false, computerPlayer, humanPlayer)
				board[i][j] = 0

				if score > bestScore {
					bestScore = score
					bestMove = [2]int{i, j}
				}
			}
		}
	}

	if bestMove[0] == -1 {
		return -1, -1, ErrNoMovesAvailable
	}

	return bestMove[0], bestMove[1], nil
}

func (s *serviceImpl) minimax(board model.GameBoard, depth int, isMaximizing bool, computerPlayer, humanPlayer int) int {
	winner := board.CheckWinner()

	if winner == computerPlayer {
		return 10 - depth
	} else if winner == humanPlayer {
		return -10 + depth
	} else if board.IsFull() {
		return 0
	}

	if isMaximizing {
		bestScore := int(math.Inf(-1))
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if board[i][j] == 0 {
					board[i][j] = computerPlayer
					score := s.minimax(board, depth+1, false, computerPlayer, humanPlayer)
					board[i][j] = 0
					bestScore = max(score, bestScore)
				}
			}
		}
		return bestScore
	} else {
		bestScore := int(math.Inf(1))
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if board[i][j] == 0 {
					board[i][j] = humanPlayer
					score := s.minimax(board, depth+1, true, computerPlayer, humanPlayer)
					board[i][j] = 0
					bestScore = min(score, bestScore)
				}
			}
		}
		return bestScore
	}
}

func (s *serviceImpl) ValidateBoard(currentBoard, updatedBoard model.GameBoard) error {
	changes := 0

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if currentBoard[i][j] != updatedBoard[i][j] {
				changes++

				if currentBoard[i][j] != 0 {
					return fmt.Errorf("cannot change existing move at (%d,%d)", i, j)
				}

				if updatedBoard[i][j] != 1 {
					return fmt.Errorf("player must place 1 at (%d,%d), but placed %d", i, j, updatedBoard[i][j])
				}
			}
		}
	}

	if changes == 0 {
		return fmt.Errorf("no move made")
	}
	if changes > 1 {
		return fmt.Errorf("multiple moves made: %d changes detected", changes)
	}

	return nil
}

func (s *serviceImpl) CheckGameCompletion(board model.GameBoard) (isComplete bool, winner int, isDraw bool) {
	winner = board.CheckWinner()
	if winner != 0 {
		return true, winner, false
	}

	if board.IsFull() {
		return true, 0, true
	}

	return false, 0, false
}

func (s *serviceImpl) MakeMove(board *model.GameBoard, row, col, player int) error {
	if row < 0 || row > 2 || col < 0 || col > 2 {
		return fmt.Errorf("invalid position (%d,%d)", row, col)
	}
	if !board.IsCellEmpty(row, col) {
		return fmt.Errorf("cell (%d,%d) is already occupied", row, col)
	}
	if player != 1 && player != 2 {
		return fmt.Errorf("invalid player %d", player)
	}

	*board = board.SetCell(row, col, player)
	return nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

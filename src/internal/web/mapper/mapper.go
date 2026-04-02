package mapper

import (
	domainModel "tic_tac_toe/internal/domain/model"
	webModel "tic_tac_toe/internal/web/model"
)

// DomainToWebResponse преобразует domain модель в web модель ответа
func DomainToWebResponse(game *domainModel.CurrentGame) webModel.GameResponse {
	return webModel.GameResponse{
		ID:     game.ID,
		Board:  game.Board,
		Status: string(game.Status),
		Winner: game.Winner,
	}
}

// WebToDomainBoard преобразует web модель в domain модель игрового поля
func WebToDomainBoard(board [3][3]int) domainModel.GameBoard {
	return domainModel.GameBoard(board)
}

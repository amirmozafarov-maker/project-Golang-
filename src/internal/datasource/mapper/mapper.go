package mapper

import (
	"time"

	datasourceModel "tic_tac_toe/internal/datasource/model"
	domainModel "tic_tac_toe/internal/domain/model"
)

// DomainToDatasource преобразует domain модель в datasource модель
func DomainToDatasource(game *domainModel.CurrentGame) datasourceModel.StoredGame {
	return datasourceModel.StoredGame{
		ID:        game.ID,
		Board:     game.Board,
		Status:    string(game.Status),
		Winner:    game.Winner,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// DatasourceToDomain преобразует datasource модель в domain модель
func DatasourceToDomain(stored datasourceModel.StoredGame) *domainModel.CurrentGame {
	return &domainModel.CurrentGame{
		ID:     stored.ID,
		Board:  stored.Board,
		Status: domainModel.GameStatus(stored.Status),
		Winner: stored.Winner,
	}
}

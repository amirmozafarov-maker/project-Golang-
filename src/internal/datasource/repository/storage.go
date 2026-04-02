package repository

import (
	"sync"

	datasourceModel "tic_tac_toe/internal/datasource/model"
)

// Storage - класс-хранилище для хранения текущих игр с потокобезопасной коллекцией
type Storage struct {
	games sync.Map
}

// NewStorage создаёт новое хранилище (singleton)
func NewStorage() *Storage {
	return &Storage{}
}

// Save сохраняет игру в хранилище
func (s *Storage) Save(stored datasourceModel.StoredGame) {
	s.games.Store(stored.ID, stored)
}

// Load загружает игру из хранилища
func (s *Storage) Load(id string) (datasourceModel.StoredGame, bool) {
	value, ok := s.games.Load(id)
	if !ok {
		return datasourceModel.StoredGame{}, false
	}
	return value.(datasourceModel.StoredGame), true
}

// Delete удаляет игру из хранилища
func (s *Storage) Delete(id string) {
	s.games.Delete(id)
}

package repository

import (
	datasourceMapper "tic_tac_toe/internal/datasource/mapper"
	domainModel "tic_tac_toe/internal/domain/model"
	domainService "tic_tac_toe/internal/domain/service"
)

// Repository - репозиторий для работы с классом-хранилищем
type Repository interface {
	SaveCurrentGame(game *domainModel.CurrentGame) error
	GetCurrentGame(id string) (*domainModel.CurrentGame, error)
	DeleteCurrentGame(id string) error
	Exists(id string) bool
}

type repositoryImpl struct {
	storage *Storage
}

// NewRepository создаёт новый репозиторий
func NewRepository(storage *Storage) Repository {
	return &repositoryImpl{
		storage: storage,
	}
}

func (r *repositoryImpl) SaveCurrentGame(game *domainModel.CurrentGame) error {
	if game == nil {
		return domainService.ErrInvalidBoard
	}
	stored := datasourceMapper.DomainToDatasource(game)
	r.storage.Save(stored)
	return nil
}

func (r *repositoryImpl) GetCurrentGame(id string) (*domainModel.CurrentGame, error) {
	stored, ok := r.storage.Load(id)
	if !ok {
		return nil, domainService.ErrInvalidBoard
	}
	return datasourceMapper.DatasourceToDomain(stored), nil
}

func (r *repositoryImpl) DeleteCurrentGame(id string) error {
	if !r.Exists(id) {
		return domainService.ErrInvalidBoard
	}
	r.storage.Delete(id)
	return nil
}

func (r *repositoryImpl) Exists(id string) bool {
	_, ok := r.storage.Load(id)
	return ok
}

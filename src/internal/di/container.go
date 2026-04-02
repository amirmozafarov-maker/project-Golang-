package di

import (
	"net/http"

	datasourceRepo "tic_tac_toe/internal/datasource/repository"
	domainService "tic_tac_toe/internal/domain/service"
	webModule "tic_tac_toe/internal/web/module"
	webRoute "tic_tac_toe/internal/web/route"
)

// Container - класс Container для описания графа зависимостей
type Container struct {
	storage    *datasourceRepo.Storage
	repository datasourceRepo.Repository
	service    domainService.Service
	controller *webModule.Controller
	router     *http.ServeMux
}

// NewContainer создаёт новый контейнер зависимостей
func NewContainer() *Container {
	container := &Container{}

	// 1. Хранилище определено в качестве singleton
	container.storage = datasourceRepo.NewStorage()

	// 2. Репозиторий для работы с классом-хранилищем
	container.repository = datasourceRepo.NewRepository(container.storage)

	// 3. Сервис для работы с репозиторием
	container.service = domainService.NewService()

	// 4. Контроллер
	container.controller = webModule.NewController(container.service, container.repository)

	// 5. Router
	container.router = webRoute.SetupRouter(container.controller)

	return container
}

// GetRouter возвращает настроенный роутер
func (c *Container) GetRouter() *http.ServeMux {
	return c.router
}

// GetStorage возвращает хранилище (singleton)
func (c *Container) GetStorage() *datasourceRepo.Storage {
	return c.storage
}

// GetRepository возвращает репозиторий
func (c *Container) GetRepository() datasourceRepo.Repository {
	return c.repository
}

// GetService возвращает сервис
func (c *Container) GetService() domainService.Service {
	return c.service
}

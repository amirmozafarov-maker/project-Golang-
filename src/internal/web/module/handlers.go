package module

import (
	"encoding/json"
	"log"
	"net/http"

	datasourceRepo "tic_tac_toe/internal/datasource/repository"
	domainModel "tic_tac_toe/internal/domain/model"
	domainService "tic_tac_toe/internal/domain/service"
	webMapper "tic_tac_toe/internal/web/mapper"
	webModel "tic_tac_toe/internal/web/model"
)

// Controller - контроллер для обработки HTTP запросов
type Controller struct {
	service    domainService.Service
	repository datasourceRepo.Repository
}

// NewController создаёт новый контроллер
func NewController(service domainService.Service, repository datasourceRepo.Repository) *Controller {
	return &Controller{
		service:    service,
		repository: repository,
	}
}

// MakeMove - метод POST /game/{UUID текущей игры}
func (c *Controller) MakeMove(w http.ResponseWriter, r *http.Request) {
	// Получаем UUID из URL
	gameID := r.PathValue("current_game_UUID")
	if gameID == "" {
		c.sendJSONError(w, "game ID is required", http.StatusBadRequest, "UUID is missing in URL")
		return
	}

	log.Printf("📥 Received move request for game: %s", gameID)

	// Загружаем или создаём игру
	game, err := c.repository.GetCurrentGame(gameID)
	if err != nil {
		log.Printf("🆕 Game not found, creating new game: %s", gameID)
		game = domainModel.NewGame(gameID)
	}

	// Проверяем, не закончена ли игра
	if game.IsFinished() {
		c.sendJSONError(w, "game is already finished", http.StatusBadRequest,
			"Cannot make move in finished game")
		return
	}

	// Декодируем запрос
	var req webModel.GameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.sendJSONError(w, "invalid request body", http.StatusBadRequest, err.Error())
		return
	}

	// Маппинг: Web -> Domain
	updatedBoard := webMapper.WebToDomainBoard(req.Board)

	// Валидация хода игрока
	if err := c.service.ValidateBoard(game.Board, updatedBoard); err != nil {
		log.Printf("❌ Validation failed for game %s: %v", gameID, err)
		c.sendJSONError(w, "invalid move", http.StatusBadRequest, err.Error())
		return
	}

	// Применяем ход игрока
	game.Board = updatedBoard
	game.UpdateGameState()

	// Сохраняем после хода игрока
	if err := c.repository.SaveCurrentGame(game); err != nil {
		log.Printf("❌ Failed to save game %s: %v", gameID, err)
		c.sendJSONError(w, "internal server error", http.StatusInternalServerError, "")
		return
	}

	// Проверяем, не закончилась ли игра после хода игрока
	if game.IsFinished() {
		log.Printf("🏁 Game %s finished after player move", gameID)
		response := webMapper.DomainToWebResponse(game)
		c.sendJSONResponse(w, response, http.StatusOK)
		return
	}

	// Ход компьютера
	row, col, err := c.service.GetNextMove(game.Board, 2)
	if err == nil {
		if err := c.service.MakeMove(&game.Board, row, col, 2); err != nil {
			log.Printf("⚠️ Computer move failed for game %s: %v", gameID, err)
		} else {
			log.Printf("🤖 Computer moved to (%d,%d) for game %s", row, col, gameID)
			game.UpdateGameState()
		}
	} else {
		log.Printf("⚠️ No computer move available for game %s: %v", gameID, err)
	}

	// Сохраняем после хода компьютера
	if err := c.repository.SaveCurrentGame(game); err != nil {
		log.Printf("❌ Failed to save game %s after computer move: %v", gameID, err)
		c.sendJSONError(w, "internal server error", http.StatusInternalServerError, "")
		return
	}

	// Отправляем ответ
	response := webMapper.DomainToWebResponse(game)
	c.sendJSONResponse(w, response, http.StatusOK)

	if game.IsFinished() {
		log.Printf("🏁 Game %s finished with status: %s", gameID, game.Status)
	}
}

// sendJSONResponse отправляет JSON ответ
func (c *Controller) sendJSONResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// sendJSONError отправляет JSON ошибку
func (c *Controller) sendJSONError(w http.ResponseWriter, message string, status int, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := webModel.ErrorResponse{
		Error:   message,
		Code:    status,
		Details: details,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Failed to encode error response: %v", err)
	}
}

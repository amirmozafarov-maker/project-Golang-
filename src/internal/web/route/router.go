package route

import (
	"net/http"

	"tic_tac_toe/internal/web/module"
)

// SetupRouter настраивает маршруты HTTP
func SetupRouter(controller *module.Controller) *http.ServeMux {
	mux := http.NewServeMux()

	// POST /game/{UUID текущей игры}
	mux.HandleFunc("POST /game/{current_game_UUID}", controller.MakeMove)

	return mux
}

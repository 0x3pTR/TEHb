package routes

import (
	"net/http"

	"github.com/0x3pTR/goProject/internal/handlers"
)

func SetupRoutes(mux *http.ServeMux, handler *handlers.Handler) {
	SetupHealthRoute(mux, handler)
	SetupUserRouts(mux, handler)
}

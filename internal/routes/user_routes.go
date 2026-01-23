package routes

import (
	"net/http"

	"github.com/0x3pTR/goProject/internal/handlers"
)

func SetupUserRouts(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("POST /user/register", handler.CreateUserHandler())
}

package handlers

import (
	"database/sql"

	"github.com/0x3pTR/goProject/internal/store"
)

type Handler struct {
	// DB instrance
	DB *sql.DB
	// Query store
	Queries *store.Queries
}

func NewHandlers(db *sql.DB, queries *store.Queries) *Handler {
	return &Handler{
		DB:      db,
		Queries: queries,
	}
}

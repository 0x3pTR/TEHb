package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/0x3pTR/goProject/internal/dtos"
	"github.com/0x3pTR/goProject/internal/store"
	"github.com/0x3pTR/goProject/internal/utils"
)

func (h *Handler) CreateUserHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var req dtos.CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		hashedPassword, err := utils.HashPassword(req.Password)

		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "error while hashing password")
			return
		}

		_, err = h.Queries.CreateUser(ctx, store.CreateUserParams{
			Username: req.Username,
			Email:    req.Email,
			Password: hashedPassword,
		})

		if err != nil {
			log.Printf("CreateUser error: %v", err) // или h.logger.Error(ctx, "CreateUser failed", err)
			utils.RespondWithError(w, http.StatusInternalServerError, "error while creating user")
			return
		}

		utils.RespondWithSuccess(w, http.StatusCreated, "user created", req.Username)
	}

}

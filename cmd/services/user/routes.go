package user

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/quad400/ecom/cmd/services/auth"
	"github.com/quad400/ecom/types"
	"github.com/quad400/ecom/utils"
)

type Handler struct {
	store types.UserStore
}

func NewHandler(store types.UserStore) *Handler {
	return &Handler{
		store: store,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/login", h.handleLogin).Methods("POST")
	router.HandleFunc("/register", h.handleRegister).Methods("POST")
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {

	var payload types.RegisterUserPayload

	if err := utils.ParseJSON(r, payload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
	}

	hashedPassword, _ := auth.HashPassword(payload.Password)

	_, err := h.store.GetUserByEmail(payload.Email)
	if err == nil {
		utils.WriteError(
			w,
			http.StatusConflict,
			fmt.Errorf("user with email %s already exists", payload.Email),
		)
	}

	err = h.store.CreateUser(types.RegisterUserPayload{
		Email:     payload.Email,
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Password:  hashedPassword,
	})

	if err != nil {
		utils.WriteError(
			w,
			http.StatusInternalServerError,
			err,
		)
	}

	utils.WriteJSON(w, http.StatusCreated, nil)

}

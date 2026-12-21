package user

import (
	"ecommerce-api/internal/api"
	"log"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /users/register", h.registerUser)
}

func (h *Handler) registerUser(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	if err := api.ReadJSON(w, r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.service.Register(req)

	if err != nil {
		log.Println("Registration failed:", err)
		api.WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	if err := api.WriteJSON(w, http.StatusCreated, user); err != nil {
		log.Println("Failed to write response:", err)
	}
}

package server

import (
	"log"
	"net/http"

	"ecommerce-api/internal/api"
	"ecommerce-api/internal/product"
	"ecommerce-api/internal/user"
)

func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", healthHandler)

	repo := product.NewRepository()

	repo.Create(product.Product{

		Name:        "Mechanical Keyboard",
		Description: "Wireless mechanical keyboard",
		Price:       499900,
		Stock:       10,
	})

	repo.Create(product.Product{
		Name:        "Gaming Mouse",
		Description: "Wireless gaming mouse",
		Price:       249900,
		Stock:       20,
	})
	productHandler := product.NewHandler(repo)
	productHandler.RegisterRoutes(mux)

	userRepo := user.NewRepository()
	userService := user.NewService(userRepo)
	userHandle := user.NewHandler(userService)

	userHandle.RegisterRoutes(mux)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	err := api.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})

	if err != nil {
		log.Println("Failed to write response:", err)
	}
}

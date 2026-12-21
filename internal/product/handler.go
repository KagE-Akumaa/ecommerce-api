package product

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"ecommerce-api/internal/api"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{
		repo: repo}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", h.getProducts)
	mux.HandleFunc("GET /products/{id}", h.getProductsByID)
	mux.HandleFunc("POST /products", h.createProduct)
	mux.HandleFunc("PUT /products/{id}", h.updateProduct)
	mux.HandleFunc("DELETE /products/{id}", h.deleteProduct)
}

func (h *Handler) getProducts(w http.ResponseWriter, r *http.Request) {
	products := h.repo.GetAll()

	if err := api.WriteJSON(w, http.StatusOK, products); err != nil {
		log.Println("Failed to write response:", err)
	}
}

func (h *Handler) getProductsByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		api.WriteJSON(w, http.StatusBadRequest, "Invalid product id")
		return
	}

	product, err := h.repo.GetByID(id)

	if errors.Is(err, ErrProductNotFound) {

		api.WriteError(w, http.StatusNotFound, "Product not found")
		return
	}

	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	api.WriteJSON(w, http.StatusOK, product)

}
func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest

	if err := api.ReadJSON(w, r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" {
		api.WriteError(w, http.StatusBadRequest, "Name is required")
		return
	}

	if req.Price <= 0 {
		api.WriteError(w, http.StatusBadRequest, "Price must be positive")
		return
	}

	if req.Stock < 0 {

		api.WriteError(w, http.StatusBadRequest, "Stock cannot be negative")
		return
	}

	product := Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	createProduct := h.repo.Create(product)

	if err := api.WriteJSON(w, http.StatusCreated, createProduct); err != nil {
		log.Println("Failed to write response:", err)
	}

}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		api.WriteError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var req UpdateProductRequest

	if err = api.ReadJSON(w, r, &req); err != nil {
		api.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" {
		api.WriteError(w, http.StatusBadRequest, "Name is required")
		return
	}

	if req.Price <= 0 {
		api.WriteError(w, http.StatusBadRequest, "Price must be positive")
		return
	}

	if req.Stock == nil || *req.Stock < 0 {
		api.WriteError(w, http.StatusBadRequest, "Valid stock is required")
		return
	}

	product := Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       *req.Stock,
	}

	updateProduct, err := h.repo.Update(id, product)

	if errors.Is(err, ErrProductNotFound) {
		api.WriteError(w, http.StatusBadRequest, "Product not found")
		return
	}

	if err != nil {

		api.WriteError(w, http.StatusInternalServerError, "Intrenal server error")
		return
	}

	if err := api.WriteJSON(w, http.StatusOK, updateProduct); err != nil {
		log.Println("Failed to write response:", err)
	}

}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		api.WriteError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	err = h.repo.Delete(id)

	if errors.Is(err, ErrProductNotFound) {
		api.WriteError(w, http.StatusBadRequest, "Product not found")
		return
	}

	if err != nil {
		api.WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

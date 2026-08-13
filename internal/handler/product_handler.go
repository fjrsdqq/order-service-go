package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"order-service/internal/model"
	"order-service/internal/service"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var product model.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "invalid JSON request body",
		})
		return
	}

	if err := h.service.Create(r.Context(), &product); err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "id must be a positive integer",
		})
		return
	}

	product, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page := 1
	if pStr := q.Get("page"); pStr != "" {
		p, err := strconv.Atoi(pStr)
		if err != nil || p <= 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:  "invalid query parameter",
				Detail: "page must be a positive integer",
			})
			return
		}
		page = p
	}

	limit := 10
	if lStr := q.Get("limit"); lStr != "" {
		l, err := strconv.Atoi(lStr)
		if err != nil || l <= 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:  "invalid query parameter",
				Detail: "limit must be a positive integer",
			})
			return
		}
		limit = l
	}

	search := q.Get("q")

	products, total, err := h.service.List(r.Context(), page, limit, search)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": products,
		"meta": map[string]any{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "id must be a positive integer",
		})
		return
	}

	var req struct {
		Name  string `json:"name"`
		Price int64  `json:"price"`
		Stock int    `json:"stock"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "invalid JSON request body",
		})
		return
	}

	product, err := h.service.Update(r.Context(), id, req.Name, req.Price, req.Stock)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func parseID(r *http.Request) (int64, error) {
	val := r.PathValue("id")
	if val == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) >= 2 {
			val = parts[len(parts)-1]
		}
	}
	id, err := strconv.ParseInt(val, 10, 64)
	if err != nil || id <= 0 {
		return 0, err
	}
	return id, nil
}

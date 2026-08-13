package handler

import (
	"encoding/json"
	"net/http"

	"order-service/internal/model"
	"order-service/internal/service"
)

type CustomerHandler struct {
	service *service.CustomerService
}

func NewCustomerHandler(service *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

func (h *CustomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var customer model.Customer
	if err := json.NewDecoder(r.Body).Decode(&customer); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "invalid JSON request body",
		})
		return
	}

	if err := h.service.Create(r.Context(), &customer); err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, customer)
}

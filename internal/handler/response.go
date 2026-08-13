package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"order-service/internal/service"
)

type ErrorResponse struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

func respondWithError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: valErr.Message,
		})
		return
	}

	var resNotFound *service.ResourceNotFoundError
	if errors.As(err, &resNotFound) {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error:  resNotFound.Resource + " not found",
			Detail: resNotFound.Error(),
		})
		return
	}

	if errors.Is(err, service.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error:  "not found",
			Detail: err.Error(),
		})
		return
	}

	if errors.Is(err, service.ErrDuplicateSKU) {
		writeJSON(w, http.StatusConflict, ErrorResponse{
			Error:  "duplicate sku",
			Detail: "product with this SKU already exists",
		})
		return
	}

	if errors.Is(err, service.ErrDuplicateEmail) {
		writeJSON(w, http.StatusConflict, ErrorResponse{
			Error:  "duplicate email",
			Detail: "customer with this email already exists",
		})
		return
	}

	var stockErr *service.InsufficientStockError
	if errors.As(err, &stockErr) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "insufficient stock",
			Detail: stockErr.Error(),
		})
		return
	}

	var transErr *service.StatusTransitionError
	if errors.As(err, &transErr) {
		writeJSON(w, http.StatusConflict, ErrorResponse{
			Error:  "invalid status transition",
			Detail: transErr.Error(),
		})
		return
	}

	if errors.Is(err, service.ErrInvalidTransition) {
		writeJSON(w, http.StatusConflict, ErrorResponse{
			Error:  "invalid status transition",
			Detail: err.Error(),
		})
		return
	}

	log.Printf("[SERVER ERROR] %v", err)
	writeJSON(w, http.StatusInternalServerError, ErrorResponse{
		Error:  "internal server error",
		Detail: "an unexpected error occurred",
	})
}

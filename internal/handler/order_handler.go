package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"order-service/internal/model"
	"order-service/internal/service"
)

type OrderHandler struct {
	service *service.OrderService
}

func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service: service}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "invalid JSON request body",
		})
		return
	}

	order, err := h.service.CreateOrder(r.Context(), req)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "id must be a positive integer",
		})
		return
	}

	order, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var customerID int64
	if cStr := q.Get("customer_id"); cStr != "" {
		c, err := strconv.ParseInt(cStr, 10, 64)
		if err != nil || c <= 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:  "invalid query parameter",
				Detail: "customer_id must be a positive integer",
			})
			return
		}
		customerID = c
	}

	status := model.OrderStatus(q.Get("status"))
	if status != "" {
		switch status {
		case model.StatusPending, model.StatusPaid, model.StatusShipped, model.StatusCompleted, model.StatusCancelled:
		default:
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:  "invalid query parameter",
				Detail: "status must be one of PENDING, PAID, SHIPPED, COMPLETED, CANCELLED",
			})
			return
		}
	}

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

	orders, total, err := h.service.List(r.Context(), customerID, status, page, limit)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": orders,
		"meta": map[string]any{
			"total": total,
		},
	})
}

func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "id must be a positive integer",
		})
		return
	}

	var req struct {
		Status model.OrderStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:  "invalid input",
			Detail: "invalid JSON request body",
		})
		return
	}

	order, err := h.service.UpdateOrderStatus(r.Context(), id, req.Status)
	if err != nil {
		respondWithError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":     order.ID,
		"status": order.Status,
	})
}

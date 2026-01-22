package handlers

import (
	"encoding/json"
	"net/http"
	"service-monitor/internal/services"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type HealthCheckHandler struct {
	healthCheckService *services.HealthCheckService
}

func NewHealthCheckHandler(healthCheckService *services.HealthCheckService) *HealthCheckHandler {
	return &HealthCheckHandler{healthCheckService: healthCheckService}
}

func (h *HealthCheckHandler) GetHealthChecks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	serviceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	// Get limit from query parameter
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	healthChecks, err := h.healthCheckService.GetHealthChecksByServiceID(serviceID, limit)
	if err != nil {
		logrus.WithError(err).WithField("service_id", serviceID).Error("Failed to get health checks")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get health checks")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, healthChecks)
}

func (h *HealthCheckHandler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.healthCheckService.GetMetrics()
	if err != nil {
		logrus.WithError(err).Error("Failed to get metrics")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get metrics")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, metrics)
}

func (h *HealthCheckHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logrus.WithError(err).Error("Failed to encode JSON response")
	}
}

func (h *HealthCheckHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := map[string]string{"error": message}
	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		logrus.WithError(err).Error("Failed to encode error response")
	}
}

package handlers

import (
	"encoding/json"
	"net/http"
	"service-monitor/internal/services"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type IncidentHandler struct {
	incidentService *services.IncidentService
}

func NewIncidentHandler(incidentService *services.IncidentService) *IncidentHandler {
	return &IncidentHandler{incidentService: incidentService}
}

func (h *IncidentHandler) GetIncidents(w http.ResponseWriter, r *http.Request) {
	// Get limit from query parameter
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	incidents, err := h.incidentService.GetAllIncidents(limit)
	if err != nil {
		logrus.WithError(err).Error("Failed to get incidents")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get incidents")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, incidents)
}

func (h *IncidentHandler) GetIncident(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid incident ID")
		return
	}

	incident, err := h.incidentService.GetIncident(id)
	if err != nil {
		logrus.WithError(err).WithField("incident_id", id).Error("Failed to get incident")
		h.writeErrorResponse(w, http.StatusNotFound, "Incident not found")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, incident)
}

func (h *IncidentHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logrus.WithError(err).Error("Failed to encode JSON response")
	}
}

func (h *IncidentHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := map[string]string{"error": message}
	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		logrus.WithError(err).Error("Failed to encode error response")
	}
}

package handlers

import (
	"encoding/json"
	"net/http"
	"service-monitor/internal/models"
	"service-monitor/internal/services"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type ServiceHandler struct {
	serviceService *services.ServiceService
}

func NewServiceHandler(serviceService *services.ServiceService) *ServiceHandler {
	return &ServiceHandler{serviceService: serviceService}
}

func (h *ServiceHandler) CreateService(w http.ResponseWriter, r *http.Request) {
	var req models.CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	service, err := h.serviceService.CreateService(&req)
	if err != nil {
		logrus.WithError(err).Error("Failed to create service")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to create service")
		return
	}

	h.writeJSONResponse(w, http.StatusCreated, service)
}

func (h *ServiceHandler) GetServices(w http.ResponseWriter, r *http.Request) {
	services, err := h.serviceService.GetAllServices()
	if err != nil {
		logrus.WithError(err).Error("Failed to get services")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get services")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, services)
}

func (h *ServiceHandler) GetService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	service, err := h.serviceService.GetService(id)
	if err != nil {
		logrus.WithError(err).WithField("service_id", id).Error("Failed to get service")
		h.writeErrorResponse(w, http.StatusNotFound, "Service not found")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, service)
}

func (h *ServiceHandler) UpdateService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	var req models.UpdateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	service, err := h.serviceService.UpdateService(id, &req)
	if err != nil {
		logrus.WithError(err).WithField("service_id", id).Error("Failed to update service")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to update service")
		return
	}

	h.writeJSONResponse(w, http.StatusOK, service)
}

func (h *ServiceHandler) DeleteService(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid service ID")
		return
	}

	if err := h.serviceService.DeleteService(id); err != nil {
		logrus.WithError(err).WithField("service_id", id).Error("Failed to delete service")
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete service")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ServiceHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logrus.WithError(err).Error("Failed to encode JSON response")
	}
}

func (h *ServiceHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := map[string]string{"error": message}
	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		logrus.WithError(err).Error("Failed to encode error response")
	}
}

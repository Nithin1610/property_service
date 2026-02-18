package handler

import (
	"encoding/json"
	"net/http"
	"property_service_v1/internal/models"
	proto "property_service_v1/internal/proto"
	"property_service_v1/internal/service"
)

type PropertyHTTPHandler struct {
	service *service.PropertyService
}

func NewPropertyHTTPHandler(service *service.PropertyService) *PropertyHTTPHandler {
	return &PropertyHTTPHandler{service: service}
}

func (h *PropertyHTTPHandler) AddProperty(w http.ResponseWriter, r *http.Request) {
	var req proto.AddPropertyRequest

	// Parse JSON body into gRPC request struct
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": "invalid JSON",
		})
		return
	}

	// Call your gRPC service directly
	resp, err := h.service.AddProperty(r.Context(), &req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": err.Error(),
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PropertyHTTPHandler) UpdateProperty(w http.ResponseWriter, r *http.Request) {
	var req proto.UpdatePropertyRequest

	// Parse JSON body into gRPC request struct
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": "invalid JSON",
		})
		return
	}

	// Call gRPC service directly
	resp, err := h.service.UpdateProperty(r.Context(), &req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": err.Error(),
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PropertyHTTPHandler) GetPropertyByID(w http.ResponseWriter, r *http.Request) {
	var req proto.GetPropertyByIdRequest

	// Parse JSON body into gRPC request struct
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": "invalid JSON",
		})
		return
	}

	// Call your gRPC service directly
	resp, err := h.service.GetPropertyByPropertyId(r.Context(), &req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": err.Error(),
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PropertyHTTPHandler) GetPropertiesByHost(w http.ResponseWriter, r *http.Request) {
	var req models.GetPropertiesByHostRequest

	// Parse JSON body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    400,
			"success": false,
			"errors":  []string{"invalid JSON"},
		})
		return
	}

	// Call service
	resp, err := h.service.GetPropertiesByHost(r.Context(), &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    500,
			"success": false,
			"errors":  []string{err.Error()},
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(resp.Code))
	json.NewEncoder(w).Encode(resp)
}

func (h *PropertyHTTPHandler) DeleteProperty(w http.ResponseWriter, r *http.Request) {
	var req models.DeletePropertyRequest

	// Parse JSON body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    400,
			"success": false,
			"errors":  []string{"invalid JSON"},
		})
		return
	}

	// Call service
	resp, err := h.service.DeleteProperty(r.Context(), &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    500,
			"success": false,
			"errors":  []string{err.Error()},
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(resp.Code))
	json.NewEncoder(w).Encode(resp)
}

func (h *PropertyHTTPHandler) AddRooms(w http.ResponseWriter, r *http.Request) {
	var req proto.AddRoomRequest

	// Parse JSON body into gRPC request struct
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": "invalid JSON",
		})
		return
	}

	// Call your gRPC service directly
	resp, err := h.service.AddRooms(r.Context(), &req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "FAIL",
			"message": err.Error(),
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PropertyHTTPHandler) CategoryDetails(w http.ResponseWriter, r *http.Request) {
	var req models.CategoryDetailsRequest

	// Parse JSON body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    400,
			"success": false,
			"errors":  []string{"invalid JSON"},
		})
		return
	}

	// Call service
	resp, err := h.service.CategoryDetails(r.Context(), &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":    500,
			"success": false,
			"errors":  []string{err.Error()},
		})
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(int(resp.Code))
	json.NewEncoder(w).Encode(resp)
}

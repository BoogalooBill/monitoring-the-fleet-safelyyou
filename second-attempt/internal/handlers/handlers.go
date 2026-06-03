package handlers

/*
	Package to define the handlers for the API endpoints
*/

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"device-statistics/internal/models"
	"device-statistics/internal/store"
)

type Handler struct {
	Store *store.Store
}

func (h *Handler) HandleHeartbeatPost(w http.ResponseWriter, r *http.Request) {
	var body models.HeartbeatPostBody
	w.Header().Set("Content-Type", "application/json")

	// Return 500 for internal server error
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Server Error"})
		log.Printf("Request failed for this reason: %v\n", err)
		return
	}
	sentAt, err := time.Parse(time.RFC3339, body.Sent)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Server Error"})
		return
	}

	// Get the device ID and check existence
	deviceID := r.PathValue("device_id")

	ok := h.Store.Update(deviceID, func(device models.DeviceMetrics) models.DeviceMetrics {
		// Check if the device has sent a heartbeat before. If not, update the FirstHeartbeat timestamp
		if device.FirstHeartbeat.IsZero() {
			device.FirstHeartbeat = sentAt
		}

		// Update last heartbeat timestamp and increment count
		device.LastHeartbeat = sentAt
		device.HeartbeatCount++

		return device
	})

	if !ok { // Return 404
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Device not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleStatsPost(w http.ResponseWriter, r *http.Request) {
	var body models.StatsPostBody
	w.Header().Set("Content-Type", "application/json")

	// Return 500 for internal server error
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Server Error"})
		log.Printf("Request failed for this reason: %v\n", err)
		return
	}

	if body.UploadTime < 0 {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Server Error"})
		return
	}

	// Check for existence
	deviceID := r.PathValue("device_id")
	ok := h.Store.Update(deviceID, func(device models.DeviceMetrics) models.DeviceMetrics {
		device.UploadTimesCount++
		device.UploadTimesSum += body.UploadTime
		return device
	})

	if !ok {
		// Return 404
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Device not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleStatsGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	deviceID := r.PathValue("device_id")
	device, ok := h.Store.Get(deviceID)

	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Device not found"})
		return
	}

	totalMinutes := int(device.LastHeartbeat.Sub(device.FirstHeartbeat).Minutes())
	if totalMinutes == 0 || device.UploadTimesCount == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Server Error"})
		return
	}

	averageUploadTime := time.Duration(device.UploadTimesSum / device.UploadTimesCount).String()
	uptime := (float64(device.HeartbeatCount) / float64(totalMinutes)) * 100

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.StatsResponse{AvgUploadTime: averageUploadTime, Uptime: uptime})
}

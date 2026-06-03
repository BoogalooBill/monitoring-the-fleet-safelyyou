package main

import (
	"encoding/csv"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type DeviceMetrics struct {
	FirstHeartbeat time.Time
	LastHeartbeat  time.Time
	HeartbeatCount int
	UploadTimes    []int
	UploadTimesSum int
}

type ErrorResponse struct {
	Error string `json:"msg"`
}

type HeartbeatPostBody struct {
	Sent string `json:"sent_at"`
}

type StatsPostBody struct {
	Sent       string `json:"sent_at"`
	UploadTime int    `json:"upload_time"`
}

type StatsResponse struct {
	AvgUploadTime string  `json:"avg_upload_time"`
	Uptime        float64 `json:"uptime"`
}

type DataResponse struct {
	DeviceID string        `json:"device_id"`
	Data     DeviceMetrics `json:"data"`
}

var (
	devices map[string]DeviceMetrics
	mut     sync.RWMutex
)

func loadDeviceSet(filePath string) map[string]DeviceMetrics {
	f, err := os.Open(filePath)
	if err != nil {
		log.Fatalln("Could not open file for "+filePath, err)
		return nil
	}
	defer f.Close()

	reader := csv.NewReader(f)

	if _, err := reader.Read(); err != nil {
		log.Fatalln("Could not read header: %w", err)
		return nil
	}

	deviceMap := map[string]DeviceMetrics{}
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		deviceMap[record[0]] = DeviceMetrics{}
	}

	return deviceMap

}

func handleHeartbeatPost(w http.ResponseWriter, r *http.Request) {
	var body HeartbeatPostBody
	w.Header().Set("Content-Type", "application/json")

	// Return 500 for internal server error
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Server Error"})
		log.Printf("Request failed for this reason: %v\n", err)
		return
	}
	sentAt, err := time.Parse(time.RFC3339, body.Sent)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Server Error"})
		return
	}

	// Get the device ID and check existence
	deviceID := r.PathValue("device_id")

	mut.Lock()
	device, ok := devices[deviceID]

	if ok {
		// Check if the device has sent a heartbeat before. If not, update the FirstHeartbeat timestamp
		if device.FirstHeartbeat.IsZero() {
			device.FirstHeartbeat = sentAt
		}

		// Update last heartbeat timestamp and increment count
		device.LastHeartbeat = sentAt
		device.HeartbeatCount++

		devices[deviceID] = device
	}
	mut.Unlock()

	if !ok { // Return 404
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Device not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleStatsPost(w http.ResponseWriter, r *http.Request) {
	var body StatsPostBody
	w.Header().Set("Content-Type", "application/json")

	// Return 500 for internal server error
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Server Error"})
		log.Printf("Request failed for this reason: %v\n", err)
		return
	}

	// Check for existence
	deviceID := r.PathValue("device_id")

	mut.Lock()
	device, ok := devices[deviceID]
	// If exists, add UploadTime and update UploadTimesSum
	if ok {
		device.UploadTimes = append(device.UploadTimes, body.UploadTime)
		device.UploadTimesSum += body.UploadTime

		devices[deviceID] = device
	}
	mut.Unlock()

	if !ok {
		// Return 404
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Device not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleStatsGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	deviceID := r.PathValue("device_id")

	mut.RLock()
	device, ok := devices[deviceID]
	mut.RUnlock()

	if ok {
		// Check if either the length of device.UploadTimes is 0 or if the total minutes between the First and LastHeartbeat is 0
		totalMinutes := int(device.LastHeartbeat.Sub(device.FirstHeartbeat).Minutes())
		log.Println(totalMinutes)
		log.Println(len(device.UploadTimes))
		if totalMinutes == 0 || len(device.UploadTimes) == 0 {
			// Return 500
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Server Error"})
			return
		}

		// Calculate average upload time
		averageUploadTime := time.Duration(device.UploadTimesSum / len(device.UploadTimes)).String()

		// Calculate average uptime
		averageUptime := (float64(device.HeartbeatCount) / float64(totalMinutes)) * 100

		// Return 200
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(StatsResponse{AvgUploadTime: averageUploadTime, Uptime: averageUptime})
		return
	} else {
		// Return 404
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Device not found"})
		return
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	devices = loadDeviceSet("devices.csv")

	http.HandleFunc("POST /api/v1/devices/{device_id}/heartbeat", handleHeartbeatPost)
	http.HandleFunc("POST /api/v1/devices/{device_id}/stats", handleStatsPost)
	http.HandleFunc("GET /api/v1/devices/{device_id}/stats", handleStatsGet)

	log.Println("Server listening on :6733")
	log.Fatal(http.ListenAndServe("127.0.0.1:6733", loggingMiddleware(http.DefaultServeMux)))
}

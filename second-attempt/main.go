package main

import (
	"log"
	"net/http"

	"device-statistics/internal/handlers"
	"device-statistics/internal/store"
	"device-statistics/middleware"
)

func main() {
	s := store.New("devices.csv")
	h := handlers.Handler{Store: s}

	http.HandleFunc("POST /api/v1/devices/{device_id}/heartbeat", h.HandleHeartbeatPost)
	http.HandleFunc("POST /api/v1/devices/{device_id}/stats", h.HandleStatsPost)
	http.HandleFunc("GET /api/v1/devices/{device_id}/stats", h.HandleStatsGet)

	log.Println("Server listening on :6733")
	log.Fatal(http.ListenAndServe("127.0.0.1:6733", middleware.Logging(http.DefaultServeMux)))
}

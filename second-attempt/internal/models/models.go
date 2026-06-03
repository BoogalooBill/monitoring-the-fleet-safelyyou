package models

/*
	Package to define the structs in use for this API
*/

import (
	"time"
)

type DeviceMetrics struct {
	FirstHeartbeat   time.Time
	LastHeartbeat    time.Time
	HeartbeatCount   int
	UploadTimesCount int
	UploadTimesSum   int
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

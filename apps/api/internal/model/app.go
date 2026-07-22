package model

import "time"

type App struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Alias        string     `json:"alias"`
	ContainerID  string     `json:"containerId"`
	InternalPort int        `json:"internalPort"`
	TunnelURL    string     `json:"tunnelUrl"`
	Status       string     `json:"status"`
	Framework    string     `json:"framework"`
	LastError    string     `json:"lastError"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	Telemetry    *Telemetry `json:"telemetry,omitempty"`
}

// Telemetry is live resource usage for a running container.
type Telemetry struct {
	CPUPercent    float64 `json:"cpuPercent"`
	MemoryUsedMb  float64 `json:"memoryUsedMb"`
	MemoryLimitMb float64 `json:"memoryLimitMb"`
	MemoryPercent float64 `json:"memoryPercent"`
	UptimeSec     int64   `json:"uptimeSec"`
}

package model

import "time"

type App struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Alias        string    `json:"alias"`
	ContainerID  string    `json:"containerId"`
	InternalPort int       `json:"internalPort"`
	TunnelURL    string    `json:"tunnelUrl"`
	Status       string    `json:"status"`
	Framework    string    `json:"framework"`
	LastError    string    `json:"lastError"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

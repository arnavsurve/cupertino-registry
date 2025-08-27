package main

import (
	"time"
)

type Package struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Description  string            `json:"description"`
	Homepage     string            `json:"homepage,omitempty"`
	License      string            `json:"license,omitempty"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
	Files        map[string]string `json:"files"`
	Checksum     string            `json:"checksum"`
	Size         int64             `json:"size"`
	UploadDate   time.Time         `json:"upload_date"`
	DownloadURL  string            `json:"download_url"`
}

type PackageInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Homepage    string   `json:"homepage,omitempty"`
	License     string   `json:"license,omitempty"`
	Versions    []string `json:"versions"`
	Latest      string   `json:"latest"`
	Downloads   int      `json:"downloads"`
}

type PackageUpload struct {
	Name         string            `json:"name" validate:"required"`
	Version      string            `json:"version" validate:"required,semver"`
	Description  string            `json:"description" validate:"required"`
	Homepage     string            `json:"homepage,omitempty"`
	License      string            `json:"license,omitempty"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
	Files        map[string]string `json:"files" validate:"required"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type SuccessResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
}

type Config struct {
	Port          string
	DatabaseFile  string
	PackagesDir   string
	AdminAPIKey   string
	BaseURL       string
	MaxUploadSize int64
	EnableCORS    bool
}


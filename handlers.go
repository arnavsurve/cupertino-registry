package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type Server struct {
	db        *Database
	config    *Config
	auth      *AuthMiddleware
	templates *template.Template
}

func NewServer(db *Database, config *Config) *Server {
	auth := NewAuthMiddleware(config.AdminAPIKey)

	funcMap := template.FuncMap{
		"formatBytes": formatBytes,
	}
	
	templates := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))

	return &Server{
		db:        db,
		config:    config,
		auth:      auth,
		templates: templates,
	}
}

func (s *Server) setupRoutes() *mux.Router {
	r := mux.NewRouter()

	if s.config.EnableCORS {
		r.Use(corsMiddleware)
	}
	r.Use(loggingMiddleware)

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/packages", s.handleListPackages).Methods("GET")
	api.HandleFunc("/packages/{name}", s.handleGetPackageInfo).Methods("GET")
	api.HandleFunc("/packages/{name}/{version}", s.handleGetPackage).Methods("GET")
	api.HandleFunc("/search", s.handleSearchPackages).Methods("GET")
	api.HandleFunc("/stats", s.handleGetStats).Methods("GET")

	api.HandleFunc("/packages", s.auth.RequireAdmin(s.handleCreatePackage)).Methods("POST")
	api.HandleFunc("/packages/{name}", s.auth.RequireAdmin(s.handleUpdatePackage)).Methods("PUT")
	api.HandleFunc("/packages/{name}", s.auth.RequireAdmin(s.handleDeletePackage)).Methods("DELETE")

	r.HandleFunc("/packages/{name}-{version}.tar.gz", s.handleDownloadPackage).Methods("GET")

	r.HandleFunc("/health", s.handleHealth).Methods("GET")

	r.HandleFunc("/", s.handleWebHome).Methods("GET")
	r.HandleFunc("/packages/{name}", s.handleWebPackageDetail).Methods("GET")

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	return r
}

func (s *Server) handleListPackages(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	packages, err := s.db.ListPackages(limit, offset)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list packages: %v", err))
		return
	}

	writeJSONResponse(w, http.StatusOK, packages)
}

func (s *Server) handleGetPackageInfo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	info, err := s.db.GetPackageInfo(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeErrorResponse(w, http.StatusNotFound, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get package info: %v", err))
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, info)
}

func (s *Server) handleGetPackage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	version := vars["version"]

	pkg, err := s.db.GetPackage(name, version)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeErrorResponse(w, http.StatusNotFound, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get package: %v", err))
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, pkg)
}

func (s *Server) handleSearchPackages(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	packages, err := s.db.SearchPackages(query, limit, offset)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to search packages: %v", err))
		return
	}

	writeJSONResponse(w, http.StatusOK, packages)
}

func (s *Server) handleCreatePackage(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > s.config.MaxUploadSize {
		writeErrorResponse(w, http.StatusRequestEntityTooLarge, "File too large")
		return
	}

	err := r.ParseMultipartForm(s.config.MaxUploadSize)
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Failed to parse multipart form: %v", err))
		return
	}

	metadataStr := r.FormValue("metadata")
	if metadataStr == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Metadata is required")
		return
	}

	var upload PackageUpload
	if err := json.Unmarshal([]byte(metadataStr), &upload); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid metadata JSON: %v", err))
		return
	}

	if err := validatePackage(&upload); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid package: %v", err))
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Failed to get uploaded file: %v", err))
		return
	}
	defer file.Close()

	if !strings.HasSuffix(fileHeader.Filename, ".tar.gz") {
		writeErrorResponse(w, http.StatusBadRequest, "File must be a .tar.gz archive")
		return
	}

	hasher := sha256.New()
	var size int64
	tempFile, err := os.CreateTemp("", "package-*.tar.gz")
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create temp file: %v", err))
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	size, err = io.Copy(io.MultiWriter(tempFile, hasher), file)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to copy file: %v", err))
		return
	}

	checksum := fmt.Sprintf("%x", hasher.Sum(nil))

	finalPath := filepath.Join(s.config.PackagesDir, fmt.Sprintf("%s-%s.tar.gz", upload.Name, upload.Version))
	if err := os.Rename(tempFile.Name(), finalPath); err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save package file: %v", err))
		return
	}

	downloadURL := fmt.Sprintf("%s/packages/%s-%s.tar.gz", s.config.BaseURL, upload.Name, upload.Version)

	pkg := &Package{
		Name:         upload.Name,
		Version:      upload.Version,
		Description:  upload.Description,
		Homepage:     upload.Homepage,
		License:      upload.License,
		Dependencies: upload.Dependencies,
		Files:        upload.Files,
		Checksum:     checksum,
		Size:         size,
		UploadDate:   time.Now(),
		DownloadURL:  downloadURL,
	}

	if err := s.db.AddPackage(pkg); err != nil {
		os.Remove(finalPath)
		if strings.Contains(err.Error(), "already exists") {
			writeErrorResponse(w, http.StatusConflict, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to add package to database: %v", err))
		}
		return
	}

	writeJSONResponse(w, http.StatusCreated, SuccessResponse{
		Success: true,
		Data:    pkg,
		Message: "Package uploaded successfully",
	})
}

func (s *Server) handleUpdatePackage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	var updates map[string]any
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	if err := s.db.UpdatePackage(name, updates); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeErrorResponse(w, http.StatusNotFound, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update package: %v", err))
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Package updated successfully",
	})
}

func (s *Server) handleDeletePackage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	packages, err := s.db.ListPackages(1000, 0)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get package versions: %v", err))
		return
	}

	var targetPackage *PackageInfo
	for _, pkg := range packages {
		if pkg.Name == name {
			targetPackage = &pkg
			break
		}
	}

	if targetPackage == nil {
		writeErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Package %s not found", name))
		return
	}

	for _, version := range targetPackage.Versions {
		filePath := filepath.Join(s.config.PackagesDir, fmt.Sprintf("%s-%s.tar.gz", name, version))
		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			log.Printf("Warning: Failed to remove package file %s: %v", filePath, err)
		}
	}

	if err := s.db.DeletePackage(name); err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeErrorResponse(w, http.StatusNotFound, err.Error())
		} else {
			writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete package: %v", err))
		}
		return
	}

	writeJSONResponse(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: "Package deleted successfully",
	})
}

func (s *Server) handleDownloadPackage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	version := vars["version"]

	pkg, err := s.db.GetPackage(name, version)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "Package not found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	filePath := filepath.Join(s.config.PackagesDir, fmt.Sprintf("%s-%s.tar.gz", name, version))

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, "Package file not found", http.StatusNotFound)
		return
	}

	clientIP := getClientIP(r)
	userAgent := r.UserAgent()

	go func() {
		if err := s.db.IncrementDownload(name, version, clientIP, userAgent); err != nil {
			log.Printf("Failed to record download: %v", err)
		}
	}()

	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s-%s.tar.gz", name, version))
	w.Header().Set("X-Package-Checksum", pkg.Checksum)
	w.Header().Set("X-Package-Size", fmt.Sprintf("%d", pkg.Size))

	http.ServeFile(w, r, filePath)
}

func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.db.GetStats()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get stats: %v", err))
		return
	}

	writeJSONResponse(w, http.StatusOK, stats)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	health := map[string]any{
		"status":    "ok",
		"timestamp": time.Now(),
		"version":   "1.0.0",
	}

	if _, err := s.db.GetStats(); err != nil {
		health["status"] = "degraded"
		health["database"] = "error"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	writeJSONResponse(w, http.StatusOK, health)
}

func (s *Server) handleWebHome(w http.ResponseWriter, r *http.Request) {
	packages, err := s.db.ListPackages(20, 0)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	stats, err := s.db.GetStats()
	if err != nil {
		log.Printf("Failed to get stats: %v", err)
		stats = make(map[string]any)
	}

	data := struct {
		Packages []PackageInfo
		Stats    map[string]any
	}{
		Packages: packages,
		Stats:    stats,
	}

	if err := s.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (s *Server) handleWebPackageDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	info, err := s.db.GetPackageInfo(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "Package not found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	packages := make([]*Package, 0, len(info.Versions))
	for _, version := range info.Versions {
		if pkg, err := s.db.GetPackage(name, version); err == nil {
			packages = append(packages, pkg)
		}
	}

	data := struct {
		Info     *PackageInfo
		Packages []*Package
		BaseURL  string
	}{
		Info:     info,
		Packages: packages,
		BaseURL:  s.config.BaseURL,
	}

	if err := s.templates.ExecuteTemplate(w, "package.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func writeJSONResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeErrorResponse(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	})
}

func validatePackage(pkg *PackageUpload) error {
	if pkg.Name == "" {
		return fmt.Errorf("package name is required")
	}
	if pkg.Version == "" {
		return fmt.Errorf("package version is required")
	}
	if pkg.Description == "" {
		return fmt.Errorf("package description is required")
	}
	if len(pkg.Files) == 0 {
		return fmt.Errorf("package files are required")
	}
	return nil
}

func getClientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		return strings.Split(xff, ",")[0]
	}
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}
	return strings.Split(r.RemoteAddr, ":")[0]
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		log.Printf("[%s] %s %s %d %v",
			time.Now().Format("2006-01-02 15:04:05"),
			r.Method,
			r.RequestURI,
			wrapped.statusCode,
			time.Since(start),
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func formatBytes(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	units := []string{"B", "KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp+1])
}


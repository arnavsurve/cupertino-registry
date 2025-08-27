package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	godotenv.Load()
	
	config := loadConfig()
	
	if err := ensureDirectories(config); err != nil {
		log.Fatalf("Failed to create directories: %v", err)
	}

	db, err := NewDatabase(config.DatabaseFile)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	server := NewServer(db, config)
	router := server.setupRoutes()

	httpServer := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Cupertino Package Registry starting on port %s", config.Port)
		log.Printf("Package storage: %s", config.PackagesDir)
		log.Printf("Database: %s", config.DatabaseFile)
		log.Printf("Base URL: %s", config.BaseURL)
		log.Printf("Admin API: %s", func() string {
			if config.AdminAPIKey != "" {
				return "Enabled"
			}
			return "Disabled"
		}())
		log.Printf("CORS: %s", func() string {
			if config.EnableCORS {
				return "Enabled"
			}
			return "Disabled"
		}())
		
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server shutdown complete")
}

func loadConfig() *Config {
	config := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseFile:   getEnv("DATABASE_FILE", "./registry.db"),
		PackagesDir:    getEnv("PACKAGES_DIR", "./packages"),
		AdminAPIKey:    getEnv("ADMIN_API_KEY", ""),
		BaseURL:        getEnv("BASE_URL", "http://localhost:8080"),
		EnableCORS:     getEnv("ENABLE_CORS", "true") == "true",
		MaxUploadSize:  parseSize(getEnv("MAX_UPLOAD_SIZE", "100MB")),
	}

	if config.AdminAPIKey == "" {
		log.Println("⚠️  Warning: ADMIN_API_KEY not set. Admin endpoints will be disabled.")
	}

	return config
}

func ensureDirectories(config *Config) error {
	dirs := []string{
		config.PackagesDir,
		filepath.Dir(config.DatabaseFile),
		"templates",
		"static",
	}

	for _, dir := range dirs {
		if dir == "." || dir == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %v", dir, err)
		}
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseSize(sizeStr string) int64 {
	if sizeStr == "" {
		return 100 * 1024 * 1024 // 100MB default
	}

	multiplier := int64(1)
	sizeStr = strings.ToUpper(sizeStr)

	if strings.HasSuffix(sizeStr, "KB") {
		multiplier = 1024
		sizeStr = strings.TrimSuffix(sizeStr, "KB")
	} else if strings.HasSuffix(sizeStr, "MB") {
		multiplier = 1024 * 1024
		sizeStr = strings.TrimSuffix(sizeStr, "MB")
	} else if strings.HasSuffix(sizeStr, "GB") {
		multiplier = 1024 * 1024 * 1024
		sizeStr = strings.TrimSuffix(sizeStr, "GB")
	}

	size, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		log.Printf("Warning: Invalid size format '%s', using 100MB default", sizeStr)
		return 100 * 1024 * 1024
	}

	return size * multiplier
}
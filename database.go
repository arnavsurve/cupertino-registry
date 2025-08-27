package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	db *sql.DB
}

func NewDatabase(filename string) (*Database, error) {
	db, err := sql.Open("sqlite3", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	database := &Database{db: db}
	if err := database.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %v", err)
	}

	return database, nil
}

func (d *Database) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS packages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		version TEXT NOT NULL,
		description TEXT NOT NULL,
		homepage TEXT,
		license TEXT,
		dependencies TEXT,
		files TEXT NOT NULL,
		checksum TEXT NOT NULL,
		size INTEGER NOT NULL,
		upload_date DATETIME NOT NULL,
		download_url TEXT NOT NULL,
		downloads INTEGER DEFAULT 0,
		UNIQUE(name, version)
	);

	CREATE INDEX IF NOT EXISTS idx_packages_name ON packages(name);
	CREATE INDEX IF NOT EXISTS idx_packages_upload_date ON packages(upload_date);

	CREATE TABLE IF NOT EXISTS download_stats (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		package_name TEXT NOT NULL,
		package_version TEXT NOT NULL,
		download_date DATETIME NOT NULL,
		ip_address TEXT,
		user_agent TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_download_stats_package ON download_stats(package_name, package_version);
	CREATE INDEX IF NOT EXISTS idx_download_stats_date ON download_stats(download_date);
	`

	_, err := d.db.Exec(schema)
	return err
}

func (d *Database) AddPackage(pkg *Package) error {
	dependenciesJSON, _ := json.Marshal(pkg.Dependencies)
	filesJSON, _ := json.Marshal(pkg.Files)

	query := `
		INSERT INTO packages (name, version, description, homepage, license, 
		                     dependencies, files, checksum, size, upload_date, download_url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, pkg.Name, pkg.Version, pkg.Description, pkg.Homepage,
		pkg.License, string(dependenciesJSON), string(filesJSON), pkg.Checksum,
		pkg.Size, pkg.UploadDate, pkg.DownloadURL)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return fmt.Errorf("package %s version %s already exists", pkg.Name, pkg.Version)
		}
		return fmt.Errorf("failed to insert package: %v", err)
	}

	return nil
}

func (d *Database) GetPackage(name, version string) (*Package, error) {
	query := `
		SELECT name, version, description, homepage, license, dependencies, 
		       files, checksum, size, upload_date, download_url
		FROM packages 
		WHERE name = ? AND version = ?
	`

	var pkg Package
	var dependenciesJSON, filesJSON string

	err := d.db.QueryRow(query, name, version).Scan(
		&pkg.Name, &pkg.Version, &pkg.Description, &pkg.Homepage,
		&pkg.License, &dependenciesJSON, &filesJSON, &pkg.Checksum,
		&pkg.Size, &pkg.UploadDate, &pkg.DownloadURL,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("package %s version %s not found", name, version)
		}
		return nil, fmt.Errorf("failed to get package: %v", err)
	}

	json.Unmarshal([]byte(dependenciesJSON), &pkg.Dependencies)
	json.Unmarshal([]byte(filesJSON), &pkg.Files)

	return &pkg, nil
}

func (d *Database) GetPackageInfo(name string) (*PackageInfo, error) {
	query := `
		SELECT DISTINCT name, description, homepage, license 
		FROM packages 
		WHERE name = ?
		LIMIT 1
	`

	var info PackageInfo
	err := d.db.QueryRow(query, name).Scan(
		&info.Name, &info.Description, &info.Homepage, &info.License,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("package %s not found", name)
		}
		return nil, fmt.Errorf("failed to get package info: %v", err)
	}

	versionsQuery := `
		SELECT version, SUM(downloads) as total_downloads
		FROM packages 
		WHERE name = ? 
		ORDER BY upload_date DESC
	`

	rows, err := d.db.Query(versionsQuery, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get package versions: %v", err)
	}
	defer rows.Close()

	totalDownloads := 0
	for rows.Next() {
		var version string
		var downloads int
		if err := rows.Scan(&version, &downloads); err != nil {
			continue
		}
		info.Versions = append(info.Versions, version)
		totalDownloads += downloads

		if info.Latest == "" {
			info.Latest = version
		}
	}

	info.Downloads = totalDownloads
	return &info, nil
}

func (d *Database) ListPackages(limit, offset int) ([]PackageInfo, error) {
	query := `
		SELECT name, description, homepage, license,
		       GROUP_CONCAT(version ORDER BY upload_date DESC) as versions,
		       SUM(downloads) as total_downloads
		FROM packages 
		GROUP BY name, description, homepage, license
		ORDER BY name
		LIMIT ? OFFSET ?
	`

	rows, err := d.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list packages: %v", err)
	}
	defer rows.Close()

	var packages []PackageInfo
	for rows.Next() {
		var info PackageInfo
		var versionsStr string

		err := rows.Scan(&info.Name, &info.Description, &info.Homepage,
			&info.License, &versionsStr, &info.Downloads)
		if err != nil {
			log.Printf("Error scanning package row: %v", err)
			continue
		}

		if versionsStr != "" {
			info.Versions = strings.Split(versionsStr, ",")
			info.Latest = info.Versions[0]
		}

		packages = append(packages, info)
	}

	return packages, nil
}

func (d *Database) SearchPackages(query string, limit, offset int) ([]PackageInfo, error) {
	searchQuery := `
		SELECT name, description, homepage, license,
		       GROUP_CONCAT(version ORDER BY upload_date DESC) as versions,
		       SUM(downloads) as total_downloads
		FROM packages 
		WHERE name LIKE ? OR description LIKE ?
		GROUP BY name, description, homepage, license
		ORDER BY 
			CASE 
				WHEN name LIKE ? THEN 1
				WHEN description LIKE ? THEN 2
				ELSE 3
			END,
			name
		LIMIT ? OFFSET ?
	`

	searchTerm := "%" + query + "%"
	exactTerm := query + "%"

	rows, err := d.db.Query(searchQuery, searchTerm, searchTerm, exactTerm, exactTerm, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search packages: %v", err)
	}
	defer rows.Close()

	var packages []PackageInfo
	for rows.Next() {
		var info PackageInfo
		var versionsStr string

		err := rows.Scan(&info.Name, &info.Description, &info.Homepage,
			&info.License, &versionsStr, &info.Downloads)
		if err != nil {
			log.Printf("Error scanning search result: %v", err)
			continue
		}

		if versionsStr != "" {
			info.Versions = strings.Split(versionsStr, ",")
			info.Latest = info.Versions[0]
		}

		packages = append(packages, info)
	}

	return packages, nil
}

func (d *Database) UpdatePackage(name string, updates map[string]any) error {
	if len(updates) == 0 {
		return fmt.Errorf("no updates provided")
	}

	setParts := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)

	for field, value := range updates {
		switch field {
		case "description", "homepage", "license":
			setParts = append(setParts, field+" = ?")
			args = append(args, value)
		default:
			return fmt.Errorf("field %s cannot be updated", field)
		}
	}

	args = append(args, name)
	query := "UPDATE packages SET " + strings.Join(setParts, ", ") + " WHERE name = ?"

	result, err := d.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update package: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("package %s not found", name)
	}

	return nil
}

func (d *Database) DeletePackage(name string) error {
	query := "DELETE FROM packages WHERE name = ?"
	result, err := d.db.Exec(query, name)
	if err != nil {
		return fmt.Errorf("failed to delete package: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("package %s not found", name)
	}

	return nil
}

func (d *Database) IncrementDownload(packageName, version, ipAddress, userAgent string) error {
	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	updateQuery := "UPDATE packages SET downloads = downloads + 1 WHERE name = ? AND version = ?"
	_, err = tx.Exec(updateQuery, packageName, version)
	if err != nil {
		return fmt.Errorf("failed to increment download count: %v", err)
	}

	insertQuery := `
		INSERT INTO download_stats (package_name, package_version, download_date, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err = tx.Exec(insertQuery, packageName, version, time.Now(), ipAddress, userAgent)
	if err != nil {
		return fmt.Errorf("failed to record download stats: %v", err)
	}

	return tx.Commit()
}

func (d *Database) GetStats() (map[string]any, error) {
	stats := make(map[string]any)

	var totalPackages, totalDownloads int
	err := d.db.QueryRow("SELECT COUNT(DISTINCT name), COALESCE(SUM(downloads), 0) FROM packages").Scan(&totalPackages, &totalDownloads)
	if err != nil {
		return nil, fmt.Errorf("failed to get basic stats: %v", err)
	}

	stats["total_packages"] = totalPackages
	stats["total_downloads"] = totalDownloads

	var totalVersions int
	err = d.db.QueryRow("SELECT COUNT(*) FROM packages").Scan(&totalVersions)
	if err != nil {
		return nil, fmt.Errorf("failed to get version count: %v", err)
	}
	stats["total_versions"] = totalVersions

	return stats, nil
}

func (d *Database) Close() error {
	return d.db.Close()
}


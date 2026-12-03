package main

import (
	"database/sql"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	frontendassets "quan-ly-phep/frontend"
	"quan-ly-phep/internal/database"
)

func TestResolveDatabasePathUsesExecutableDirectory(t *testing.T) {
	tempDir := t.TempDir()
	executable := filepath.Join(tempDir, "QuanLyPhep.exe")
	got, err := resolveDatabasePathFor(executable, "")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(tempDir, "data", "don_vi.db")
	if got != want {
		t.Fatalf("database path = %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Dir(got)); err != nil {
		t.Fatalf("database directory was not created: %v", err)
	}

	configuredDir := filepath.Join(tempDir, "custom-data")
	got, err = resolveDatabasePathFor("", configuredDir)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(configuredDir, "don_vi.db"); got != want {
		t.Fatalf("configured database path = %q, want %q", got, want)
	}
}

func TestResolveWindowsDatabasePathMigratesLegacyDatabase(t *testing.T) {
	tempDir := t.TempDir()
	legacyDataDir := filepath.Join(tempDir, "old-working-directory", "data")
	if err := os.MkdirAll(legacyDataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacyDBPath := filepath.Join(legacyDataDir, "don_vi.db")
	legacyDB := database.InitDB(legacyDBPath)
	if _, err := legacyDB.Exec(`
		INSERT INTO Users (username, password, ho_ten, role)
		VALUES ('legacy-user', 'secret', 'Legacy User', 'admin')
	`); err != nil {
		t.Fatal(err)
	}
	if err := legacyDB.Close(); err != nil {
		t.Fatal(err)
	}

	executable := filepath.Join(tempDir, "app", "QuanLyPhep.exe")
	configDir := filepath.Join(tempDir, "user-config")
	workingDir := filepath.Join(tempDir, "old-working-directory")
	got, err := resolveWindowsDatabasePathFor(executable, configDir, workingDir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(configDir, "QuanLyPhep", "data", "don_vi.db")
	if got != want {
		t.Fatalf("database path = %q, want %q", got, want)
	}

	migratedDB, err := sql.Open("sqlite", got)
	if err != nil {
		t.Fatal(err)
	}
	defer migratedDB.Close()
	var name string
	if err := migratedDB.QueryRow(`SELECT ho_ten FROM Users WHERE username = 'legacy-user'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Legacy User" {
		t.Fatalf("migrated user = %q, want %q", name, "Legacy User")
	}
}

func TestServeFrontendServesEmbeddedBuildAndSpaRoutes(t *testing.T) {
	distFS, err := fs.Sub(frontendassets.FS, "dist")
	if err != nil {
		t.Fatal(err)
	}
	handler := serveFrontend(distFS)

	indexResponse := httptest.NewRecorder()
	handler.ServeHTTP(indexResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	if indexResponse.Code != http.StatusOK {
		t.Fatalf("root status = %d, want %d", indexResponse.Code, http.StatusOK)
	}
	if !strings.Contains(indexResponse.Body.String(), "Quản lý phép | Quân lực") {
		t.Fatal("root response does not contain the embedded frontend title")
	}
	if !strings.Contains(indexResponse.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("root content type = %q, want HTML", indexResponse.Header().Get("Content-Type"))
	}
	for _, match := range regexp.MustCompile(`(?:src|href)="(/[^"]+)"`).FindAllStringSubmatch(indexResponse.Body.String(), -1) {
		assetResponse := httptest.NewRecorder()
		handler.ServeHTTP(assetResponse, httptest.NewRequest(http.MethodGet, match[1], nil))
		if assetResponse.Code != http.StatusOK {
			t.Errorf("embedded asset %q returned status %d", match[1], assetResponse.Code)
		}
		var expectedContentType string
		switch {
		case strings.HasSuffix(match[1], ".js"):
			expectedContentType = "text/javascript"
		case strings.HasSuffix(match[1], ".css"):
			expectedContentType = "text/css"
		case strings.HasSuffix(match[1], ".svg"):
			expectedContentType = "image/svg+xml"
		}
		if expectedContentType != "" && !strings.Contains(assetResponse.Header().Get("Content-Type"), expectedContentType) {
			t.Errorf("embedded asset %q content type = %q, want %q", match[1], assetResponse.Header().Get("Content-Type"), expectedContentType)
		}
	}

	spaResponse := httptest.NewRecorder()
	handler.ServeHTTP(spaResponse, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if spaResponse.Code != http.StatusOK || spaResponse.Body.String() != indexResponse.Body.String() {
		t.Fatalf("SPA route returned status %d instead of the embedded index", spaResponse.Code)
	}

	apiResponse := httptest.NewRecorder()
	handler.ServeHTTP(apiResponse, httptest.NewRequest(http.MethodGet, "/api/not-found", nil))
	if apiResponse.Code != http.StatusNotFound {
		t.Fatalf("unknown API route status = %d, want %d", apiResponse.Code, http.StatusNotFound)
	}

	missingAssetResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingAssetResponse, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if missingAssetResponse.Code != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want %d", missingAssetResponse.Code, http.StatusNotFound)
	}
}

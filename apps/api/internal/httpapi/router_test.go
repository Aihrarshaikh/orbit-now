package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"deploy-platform/api/internal/database"
	"deploy-platform/api/internal/deploy"
	"deploy-platform/api/internal/gateway"
)

func TestHealthAndEmptyApps(t *testing.T) {
	tempDir := t.TempDir()
	db, err := database.Open(filepath.Join(tempDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	router := NewRouter(db, deploy.NewService(db, tempDir, gateway.NewManager()), gateway.NewManager(), tempDir, 3000)

	healthRequest := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	healthResponse := httptest.NewRecorder()
	router.ServeHTTP(healthResponse, healthRequest)

	if healthResponse.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", healthResponse.Code, http.StatusOK)
	}

	var health struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(healthResponse.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.Status != "healthy" {
		t.Fatalf("health = %q, want healthy", health.Status)
	}

	appsRequest := httptest.NewRequest(http.MethodGet, "/api/apps", nil)
	appsResponse := httptest.NewRecorder()
	router.ServeHTTP(appsResponse, appsRequest)

	if appsResponse.Code != http.StatusOK {
		t.Fatalf("apps status = %d, want %d", appsResponse.Code, http.StatusOK)
	}
	if appsResponse.Body.String() != `{"apps":[]}` {
		t.Fatalf("apps body = %s, want empty list", appsResponse.Body.String())
	}
}

func TestListAppsWithRow(t *testing.T) {
	tempDir := t.TempDir()
	db, err := database.Open(filepath.Join(tempDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
		INSERT INTO apps (id, name, alias, status, created_at, updated_at)
		VALUES ('abc123', 'Demo', 'demo', 'queued', '2026-07-18T00:00:00Z', '2026-07-18T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}

	router := NewRouter(db, deploy.NewService(db, tempDir, gateway.NewManager()), gateway.NewManager(), tempDir, 3000)
	request := httptest.NewRequest(http.MethodGet, "/api/apps", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("apps status = %d, body = %s", response.Code, response.Body.String())
	}

	var payload struct {
		Apps []struct {
			ID        string `json:"id"`
			Alias     string `json:"alias"`
			Status    string `json:"status"`
			CreatedAt string `json:"createdAt"`
		} `json:"apps"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Apps) != 1 || payload.Apps[0].Alias != "demo" {
		t.Fatalf("unexpected apps payload: %s", response.Body.String())
	}
}

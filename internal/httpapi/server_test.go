package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/store"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	app, err := service.New(store.NewMemory(), nil, service.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return New(app)
}

func TestHealthAndFrontendAreServed(t *testing.T) {
	server := testServer(t)
	for _, path := range []string{"/api/health", "/"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, response.Code)
		}
		if path == "/" && !strings.Contains(response.Body.String(), "InventoryFlow") {
			t.Fatalf("frontend missing product signal")
		}
	}
}

func TestCreateSKURejectsUnknownJSONField(t *testing.T) {
	server := testServer(t)
	request := httptest.NewRequest(http.MethodPost, "/api/skus", strings.NewReader(`{"code":"A","name":"Item","unit":"each","unknown":true}`))
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body)
	}
}

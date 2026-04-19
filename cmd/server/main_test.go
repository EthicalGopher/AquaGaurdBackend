package main

import (
	"net/http/httptest"
	"testing"

	"github.com/AquaGaurdBackend/internal/config"
)

func TestServer(t *testing.T) {
	// Setup Test DB for integration test
	config.SetupTestDB()
	
	app := server()

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
	}{
		{
			name:           "Health Check",
			method:         "GET",
			url:            "/health",
			expectedStatus: 200,
		},
		{
			name:           "API Base Route (Unauthenticated)",
			method:         "GET",
			url:            "/rest/api/v1/reports",
			expectedStatus: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.url, nil)
			resp, _ := app.Test(req)

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d for %s, got %d", tt.expectedStatus, tt.url, resp.StatusCode)
			}
		})
	}
}

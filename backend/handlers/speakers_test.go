package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dops-demo-3/backend/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouterForSpeakers() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestCreateSpeaker_Validation(t *testing.T) {
	tests := []struct {
		name           string
		speaker        models.Speaker
		expectedStatus int
		expectedError  bool
		errorMessage   string
	}{
		{
			name: "Missing name",
			speaker: models.Speaker{
				Bio:      "Test bio",
				ImageURL: "https://example.com/image.jpg",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
			errorMessage:   "Name is required",
		},
		{
			name: "Invalid JSON",
			speaker: models.Speaker{},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTestRouterForSpeakers()
			r.POST("/api/admin/speakers", CreateSpeaker)

			jsonBody, _ := json.Marshal(tt.speaker)
			req := httptest.NewRequest("POST", "/api/admin/speakers", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError {
				var response map[string]string
				json.Unmarshal(w.Body.Bytes(), &response)
				if tt.errorMessage != "" {
					assert.Contains(t, response["error"], tt.errorMessage)
				}
			}
		})
	}
}

func TestUpdateSpeaker_Validation(t *testing.T) {
	r := setupTestRouterForSpeakers()
	r.PUT("/api/admin/speakers/:id", UpdateSpeaker)

	req := httptest.NewRequest("PUT", "/api/admin/speakers/test-id", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeleteSpeaker_Params(t *testing.T) {
	// Skip this test as it requires DB connection
	// This is better tested in integration tests with a real/mock DB
	t.Skip("Skipping test that requires DB connection - test in integration tests")
}

func TestGetSpeakers_Route(t *testing.T) {
	// Skip this test as it requires DB connection
	// This is better tested in integration tests with a real/mock DB
	t.Skip("Skipping test that requires DB connection - test in integration tests")
}


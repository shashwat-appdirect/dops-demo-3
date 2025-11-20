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

func setupTestRouterForSessions() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestCreateSession_Validation(t *testing.T) {
	tests := []struct {
		name           string
		session        models.Session
		expectedStatus int
		expectedError  bool
		errorMessage   string
	}{
		{
			name: "Missing title",
			session: models.Session{
				Description: "Test description",
				Time:        "10:00 AM",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
			errorMessage:   "Title is required",
		},
		{
			name: "Invalid JSON",
			session: models.Session{},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTestRouterForSessions()
			r.POST("/api/admin/sessions", CreateSession)

			jsonBody, _ := json.Marshal(tt.session)
			req := httptest.NewRequest("POST", "/api/admin/sessions", bytes.NewBuffer(jsonBody))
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

func TestUpdateSession_Validation(t *testing.T) {
	r := setupTestRouterForSessions()
	r.PUT("/api/admin/sessions/:id", UpdateSession)

	req := httptest.NewRequest("PUT", "/api/admin/sessions/test-id", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeleteSession_Params(t *testing.T) {
	// Skip this test as it requires DB connection
	// This is better tested in integration tests with a real/mock DB
	t.Skip("Skipping test that requires DB connection - test in integration tests")
}

func TestGetSessions_Route(t *testing.T) {
	// Skip this test as it requires DB connection
	// This is better tested in integration tests with a real/mock DB
	t.Skip("Skipping test that requires DB connection - test in integration tests")
}


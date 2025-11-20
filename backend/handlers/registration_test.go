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

func setupTestRouterForRegistration() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestRegisterAttendee_Validation(t *testing.T) {
	tests := []struct {
		name           string
		attendee       models.Attendee
		expectedStatus int
		expectedError  bool
		errorMessage   string
	}{
		{
			name: "Missing name",
			attendee: models.Attendee{
				Email:       "john@example.com",
				Designation: "Engineer",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
			errorMessage:   "Name, Email, and Designation are required",
		},
		{
			name: "Missing email",
			attendee: models.Attendee{
				Name:        "John Doe",
				Designation: "Engineer",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
			errorMessage:   "Name, Email, and Designation are required",
		},
		{
			name: "Missing designation",
			attendee: models.Attendee{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
			errorMessage:   "Name, Email, and Designation are required",
		},
		{
			name: "Invalid JSON",
			attendee: models.Attendee{},
			expectedStatus: http.StatusBadRequest,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTestRouterForRegistration()
			r.POST("/api/register", RegisterAttendee)

			jsonBody, _ := json.Marshal(tt.attendee)
			req := httptest.NewRequest("POST", "/api/register", bytes.NewBuffer(jsonBody))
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


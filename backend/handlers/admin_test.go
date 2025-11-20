package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	// Setup session middleware for testing
	store := cookie.NewStore([]byte("test-secret"))
	r.Use(sessions.Sessions("session", store))
	
	return r
}

func TestAdminLogin(t *testing.T) {
	// Setup test environment
	os.Setenv("ADMIN_PASSWORD", "test-password")
	defer os.Unsetenv("ADMIN_PASSWORD")

	tests := []struct {
		name           string
		password       string
		expectedStatus int
		expectedError  bool
	}{
		{
			name:           "Valid password",
			password:       "test-password",
			expectedStatus: http.StatusOK,
			expectedError:  false,
		},
		{
			name:           "Invalid password",
			password:       "wrong-password",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
		{
			name:           "Empty password",
			password:       "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := setupTestRouter()
			r.POST("/api/admin/login", AdminLogin)

			body := map[string]string{"password": tt.password}
			jsonBody, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/api/admin/login", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError {
				var response map[string]string
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response["error"], "Invalid password")
			} else {
				var response map[string]string
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, "Login successful", response["message"])
			}
		})
	}
}

func TestAdminLogin_MissingPasswordConfig(t *testing.T) {
	os.Unsetenv("ADMIN_PASSWORD")
	defer os.Setenv("ADMIN_PASSWORD", "test-password")

	r := setupTestRouter()
	r.POST("/api/admin/login", AdminLogin)

	body := map[string]string{"password": "test-password"}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/admin/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Contains(t, response["error"], "Admin password not configured")
}

func TestAdminLogin_InvalidJSON(t *testing.T) {
	os.Setenv("ADMIN_PASSWORD", "test-password")
	defer os.Unsetenv("ADMIN_PASSWORD")

	r := setupTestRouter()
	r.POST("/api/admin/login", AdminLogin)

	req := httptest.NewRequest("POST", "/api/admin/login", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminLogout(t *testing.T) {
	r := setupTestRouter()
	r.POST("/api/admin/logout", AdminLogout)

	req := httptest.NewRequest("POST", "/api/admin/logout", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "Logged out successfully", response["message"])
}


package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"dops-demo-3/backend/handlers"
	"dops-demo-3/backend/middleware"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupIntegrationRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	// Setup session middleware
	store := cookie.NewStore([]byte("test-secret"))
	r.Use(sessions.Sessions("session", store))
	
	// Public routes
	public := r.Group("/api")
	{
		public.GET("/sessions", handlers.GetSessions)
		public.GET("/speakers", handlers.GetSpeakers)
		public.GET("/attendees/count", handlers.GetAttendeeCount)
		public.POST("/register", handlers.RegisterAttendee)
	}

	// Admin routes
	admin := r.Group("/api/admin")
	{
		admin.POST("/login", handlers.AdminLogin)
		admin.POST("/logout", handlers.AdminLogout)
		
		adminProtected := admin.Group("")
		adminProtected.Use(middleware.RequireAuth())
		{
			adminProtected.GET("/attendees", handlers.GetAttendees)
			adminProtected.GET("/attendees/:id", handlers.GetAttendeeByID)
			adminProtected.GET("/attendees/stats", handlers.GetAttendeeStats)
			
			adminProtected.GET("/speakers", handlers.GetSpeakers)
			adminProtected.POST("/speakers", handlers.CreateSpeaker)
			adminProtected.PUT("/speakers/:id", handlers.UpdateSpeaker)
			adminProtected.DELETE("/speakers/:id", handlers.DeleteSpeaker)
			
			adminProtected.GET("/sessions", handlers.GetSessions)
			adminProtected.POST("/sessions", handlers.CreateSession)
			adminProtected.PUT("/sessions/:id", handlers.UpdateSession)
			adminProtected.DELETE("/sessions/:id", handlers.DeleteSession)
		}
	}
	
	return r
}

func setupTestEnv() {
	os.Setenv("ADMIN_PASSWORD", "test-password")
	os.Setenv("SESSION_SECRET", "test-session-secret")
	os.Setenv("FIRESTORE_SUBSET_ID", "test-subset")
}

func TestIntegration_AdminLoginFlow(t *testing.T) {
	setupTestEnv()
	r := setupIntegrationRouter()

	// Test login
	loginBody := map[string]string{"password": "test-password"}
	jsonBody, _ := json.Marshal(loginBody)
	req := httptest.NewRequest("POST", "/api/admin/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var loginResponse map[string]string
	json.Unmarshal(w.Body.Bytes(), &loginResponse)
	assert.Equal(t, "Login successful", loginResponse["message"])

	// Test logout
	req2 := httptest.NewRequest("POST", "/api/admin/logout", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)
}

func TestIntegration_ProtectedRouteWithoutAuth(t *testing.T) {
	setupTestEnv()
	r := setupIntegrationRouter()

	req := httptest.NewRequest("GET", "/api/admin/attendees", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// Note: Full integration tests with Firestore would require:
// 1. Firestore emulator running, OR
// 2. Test Firestore project setup
// These tests verify the API structure and routing work correctly


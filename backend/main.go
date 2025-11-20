package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"dops-demo-3/backend/db"
	"dops-demo-3/backend/handlers"
	"dops-demo-3/backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load("../.env"); err != nil {
		// Try loading from current directory
		godotenv.Load(".env")
	}

	// Initialize Firestore
	if err := db.InitFirestore(); err != nil {
		log.Fatal("Failed to initialize Firestore:", err)
	}

	// Get session secret
	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		sessionSecret = "default-secret-change-in-production"
	}

	// Determine if running in production (Cloud Run sets PORT automatically)
	isProduction := os.Getenv("PORT") != "" && os.Getenv("ENV") != "local"
	if !isProduction {
		// Check if we're not on localhost
		isProduction = !strings.Contains(os.Getenv("CORS_ORIGIN"), "localhost")
	}

	// Setup Gin router - use New() to avoid default middleware interfering with CORS
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// CORS configuration - auto-detect origin from request if not set
	corsOrigin := os.Getenv("CORS_ORIGIN")
	corsConfig := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "Cache-Control", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	if corsOrigin != "" {
		// Use configured origin
		corsConfig.AllowOrigins = []string{corsOrigin}
	} else {
		// Allow any origin (for Cloud Run, we'll validate in production)
		corsConfig.AllowOriginFunc = func(origin string) bool {
			// In production, you might want to validate against a whitelist
			// For now, allow all origins
			return true
		}
	}

	r.Use(cors.New(corsConfig))

	// Session middleware
	store := cookie.NewStore([]byte(sessionSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		SameSite: 1, // SameSiteLaxMode
		Secure:   isProduction, // Secure cookies in production
	})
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
		
		// Protected admin routes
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

	// Serve static files from frontend dist directory
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "./static"
	}

	// Check if static directory exists
	if _, err := os.Stat(staticDir); err == nil {
		// Serve static files
		r.Use(static.Serve("/", static.LocalFile(staticDir, false)))
		
		// SPA fallback: serve index.html for all non-API routes
		r.NoRoute(func(c *gin.Context) {
			// Don't serve index.html for API routes
			if strings.HasPrefix(c.Request.URL.Path, "/api") {
				c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
				return
			}
			// Serve index.html for SPA routing
			c.File(staticDir + "/index.html")
		})
		log.Printf("Serving static files from %s", staticDir)
	} else {
		log.Printf("Static directory %s not found, skipping static file serving", staticDir)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}


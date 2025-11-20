package handlers

import (
	"net/http"
	"os"

	"dops-demo-3/backend/db"
	"dops-demo-3/backend/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

func AdminLogin(c *gin.Context) {
	var loginReq struct {
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Admin password not configured"})
		return
	}

	if loginReq.Password != adminPassword {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	session := sessions.Default(c)
	session.Set("authenticated", true)
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Login successful"})
}

func AdminLogout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func GetAttendees(c *gin.Context) {
	iter := db.GetCollection("attendees").OrderBy("registeredAt", firestore.Desc).Documents(c.Request.Context())
	defer iter.Stop()

	var attendees []models.Attendee
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendees"})
			return
		}

		var attendee models.Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		attendee.ID = doc.Ref.ID
		attendees = append(attendees, attendee)
	}

	c.JSON(http.StatusOK, attendees)
}

func GetAttendeeByID(c *gin.Context) {
	id := c.Param("id")
	doc, err := db.GetCollection("attendees").Doc(id).Get(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Attendee not found"})
		return
	}

	var attendee models.Attendee
	if err := doc.DataTo(&attendee); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse attendee"})
		return
	}
	attendee.ID = doc.Ref.ID

	c.JSON(http.StatusOK, attendee)
}

func GetAttendeeStats(c *gin.Context) {
	iter := db.GetCollection("attendees").Documents(c.Request.Context())
	defer iter.Stop()

	designationMap := make(map[string]int)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stats"})
			return
		}

		var attendee models.Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		designationMap[attendee.Designation]++
	}

	var stats []models.AttendeeStats
	for designation, count := range designationMap {
		stats = append(stats, models.AttendeeStats{
			Designation: designation,
			Count:       count,
		})
	}

	c.JSON(http.StatusOK, stats)
}


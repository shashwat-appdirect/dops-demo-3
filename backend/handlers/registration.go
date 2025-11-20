package handlers

import (
	"net/http"
	"time"

	"dops-demo-3/backend/db"
	"dops-demo-3/backend/models"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/iterator"
)

func RegisterAttendee(c *gin.Context) {
	var attendee models.Attendee
	if err := c.ShouldBindJSON(&attendee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate required fields
	if attendee.Name == "" || attendee.Email == "" || attendee.Designation == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name, Email, and Designation are required"})
		return
	}

	// Check if email already exists
	iter := db.GetCollection("attendees").Where("email", "==", attendee.Email).Documents(c.Request.Context())
	defer iter.Stop()
	
	_, err := iter.Next()
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	attendee.RegisteredAt = time.Now()
	docRef, _, err := db.GetCollection("attendees").Add(c.Request.Context(), attendee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register attendee"})
		return
	}

	attendee.ID = docRef.ID
	c.JSON(http.StatusCreated, attendee)
}

func GetAttendeeCount(c *gin.Context) {
	iter := db.GetCollection("attendees").Documents(c.Request.Context())
	defer iter.Stop()

	count := 0
	for {
		_, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get count"})
			return
		}
		count++
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}


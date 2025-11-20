package handlers

import (
	"net/http"
	"time"

	"dops-demo-3/backend/db"
	"dops-demo-3/backend/models"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/iterator"
)

func GetSpeakers(c *gin.Context) {
	iter := db.GetCollection("speakers").Documents(c.Request.Context())
	defer iter.Stop()

	var speakers []models.Speaker
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch speakers"})
			return
		}

		var speaker models.Speaker
		data := doc.Data()
		
		// Map all fields manually to handle both old and new formats
		if name, ok := data["name"].(string); ok {
			speaker.Name = name
		}
		if bio, ok := data["bio"].(string); ok {
			speaker.Bio = bio
		}
		if imageUrl, ok := data["imageUrl"].(string); ok {
			speaker.ImageURL = imageUrl
		}
		if twitter, ok := data["twitter"].(string); ok {
			speaker.Twitter = twitter
		}
		
		// Handle both linkedIn and linkedInUrl field names
		if linkedIn, ok := data["linkedIn"].(string); ok && linkedIn != "" {
			speaker.LinkedIn = linkedIn
		} else if linkedInUrl, ok := data["linkedInUrl"].(string); ok && linkedInUrl != "" {
			speaker.LinkedIn = linkedInUrl
		}
		
		// Handle timestamps if they exist
		if createdAt, ok := data["createdAt"]; ok {
			if ts, ok := createdAt.(time.Time); ok {
				speaker.CreatedAt = ts
			}
		}
		if updatedAt, ok := data["updatedAt"]; ok {
			if ts, ok := updatedAt.(time.Time); ok {
				speaker.UpdatedAt = ts
			}
		}
		
		speaker.ID = doc.Ref.ID
		speakers = append(speakers, speaker)
	}

	c.JSON(http.StatusOK, speakers)
}

func CreateSpeaker(c *gin.Context) {
	var speaker models.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if speaker.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	now := time.Now()
	speaker.CreatedAt = now
	speaker.UpdatedAt = now

	docRef, _, err := db.GetCollection("speakers").Add(c.Request.Context(), speaker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create speaker"})
		return
	}

	speaker.ID = docRef.ID
	c.JSON(http.StatusCreated, speaker)
}

func UpdateSpeaker(c *gin.Context) {
	id := c.Param("id")
	var speaker models.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	speaker.UpdatedAt = time.Now()
	_, err := db.GetCollection("speakers").Doc(id).Set(c.Request.Context(), speaker)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update speaker"})
		return
	}

	speaker.ID = id
	c.JSON(http.StatusOK, speaker)
}

func DeleteSpeaker(c *gin.Context) {
	id := c.Param("id")
	_, err := db.GetCollection("speakers").Doc(id).Delete(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete speaker"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Speaker deleted successfully"})
}


package handlers

import (
	"net/http"
	"reflect"
	"time"

	"dops-demo-3/backend/db"
	"dops-demo-3/backend/models"

	"github.com/gin-gonic/gin"
	"google.golang.org/api/iterator"
)

func GetSessions(c *gin.Context) {
	iter := db.GetCollection("sessions").Documents(c.Request.Context())
	defer iter.Stop()

	var sessions []models.Session
	speakerMap := make(map[string]*models.Speaker)

	// First, collect all sessions
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sessions"})
			return
		}

		data := doc.Data()
		
		// Create a clean session struct to avoid any field pollution
		session := models.Session{
			ID: doc.Ref.ID,
		}
		
		// Map all fields manually to handle both old and new formats
		if title, ok := data["title"].(string); ok {
			session.Title = title
		}
		if desc, ok := data["description"].(string); ok {
			session.Description = desc
		}
		if timeStr, ok := data["time"].(string); ok {
			session.Time = timeStr
		}
		
		// Handle both speakerId (string) and speakerIds (array) formats
		if speakerID, ok := data["speakerId"].(string); ok && speakerID != "" {
			session.SpeakerID = speakerID
		} else if speakerIDsRaw, exists := data["speakerIds"]; exists && speakerIDsRaw != nil {
			// Handle different array types from Firestore
			// Use reflection to handle any slice type
			reflectValue := reflect.ValueOf(speakerIDsRaw)
			if reflectValue.Kind() == reflect.Slice && reflectValue.Len() > 0 {
				firstElem := reflectValue.Index(0)
				if firstElem.Kind() == reflect.String {
					session.SpeakerID = firstElem.String()
				} else if firstElem.Kind() == reflect.Interface {
					if strVal, ok := firstElem.Interface().(string); ok {
						session.SpeakerID = strVal
					}
				}
			}
		}
		
		// Handle timestamps if they exist (Firestore timestamps)
		if createdAt, ok := data["createdAt"]; ok {
			if ts, ok := createdAt.(time.Time); ok {
				session.CreatedAt = ts
			} else {
				// Try Firestore timestamp type
				session.CreatedAt = time.Now()
			}
		}
		if updatedAt, ok := data["updatedAt"]; ok {
			if ts, ok := updatedAt.(time.Time); ok {
				session.UpdatedAt = ts
			} else {
				session.UpdatedAt = time.Now()
			}
		}
		
		sessions = append(sessions, session)
		
		// Track speaker IDs we need to fetch
		if session.SpeakerID != "" {
			speakerMap[session.SpeakerID] = nil
		}
	}

	// Fetch all speakers
	for speakerID := range speakerMap {
		doc, err := db.GetCollection("speakers").Doc(speakerID).Get(c.Request.Context())
		if err == nil {
			var speaker models.Speaker
			data := doc.Data()
			
			// Map fields manually to handle both formats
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
			// Handle both linkedIn and linkedInUrl
			if linkedIn, ok := data["linkedIn"].(string); ok && linkedIn != "" {
				speaker.LinkedIn = linkedIn
			} else if linkedInUrl, ok := data["linkedInUrl"].(string); ok && linkedInUrl != "" {
				speaker.LinkedIn = linkedInUrl
			}
			
			speaker.ID = doc.Ref.ID
			speakerMap[speakerID] = &speaker
		}
	}

	// Attach speakers to sessions
	for i := range sessions {
		if sessions[i].SpeakerID != "" {
			sessions[i].Speaker = speakerMap[sessions[i].SpeakerID]
		}
	}

	// Return sessions directly - the struct should serialize correctly
	// The clean struct creation ensures no extra fields
	c.JSON(http.StatusOK, sessions)
}

func CreateSession(c *gin.Context) {
	var session models.Session
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if session.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	now := time.Now()
	session.CreatedAt = now
	session.UpdatedAt = now

	docRef, _, err := db.GetCollection("sessions").Add(c.Request.Context(), session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session"})
		return
	}

	session.ID = docRef.ID
	c.JSON(http.StatusCreated, session)
}

func UpdateSession(c *gin.Context) {
	id := c.Param("id")
	var session models.Session
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	session.UpdatedAt = time.Now()
	_, err := db.GetCollection("sessions").Doc(id).Set(c.Request.Context(), session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update session"})
		return
	}

	session.ID = id
	c.JSON(http.StatusOK, session)
}

func DeleteSession(c *gin.Context) {
	id := c.Param("id")
	_, err := db.GetCollection("sessions").Doc(id).Delete(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Session deleted successfully"})
}


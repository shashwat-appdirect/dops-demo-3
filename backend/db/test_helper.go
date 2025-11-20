package db

import (
	"os"
)

var MockClient *MockFirestoreClient

// InitMockFirestore initializes a mock Firestore client for testing
func InitMockFirestore() {
	MockClient = NewMockFirestoreClient()
	Client = nil // Clear real client
}

// GetMockCollection returns a mock collection for testing
func GetMockCollection(collectionName string) *MockCollection {
	if MockClient == nil {
		InitMockFirestore()
	}
	return MockClient.GetMockCollection(collectionName)
}

// ResetMockFirestore clears all mock data
func ResetMockFirestore() {
	if MockClient != nil {
		MockClient.Collections = make(map[string]*MockCollection)
	}
}

// SetupTestEnv sets up test environment variables
func SetupTestEnv() {
	os.Setenv("ADMIN_PASSWORD", "test-password")
	os.Setenv("SESSION_SECRET", "test-session-secret")
	os.Setenv("FIRESTORE_SUBSET_ID", "test-subset")
	os.Setenv("FIREBASE_SERVICE_ACCOUNT_PATH", "/dev/null")
}


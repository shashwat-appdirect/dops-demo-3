package db

import (
	"context"
	"errors"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
)

// MockFirestoreClient is a mock implementation of Firestore for testing
type MockFirestoreClient struct {
	Collections map[string]*MockCollection
}

type MockCollection struct {
	Documents map[string]map[string]interface{}
	Queries   []MockQuery
}

type MockQuery struct {
	Field    string
	Operator string
	Value    interface{}
	OrderBy  string
	OrderDir firestore.Direction
}

type MockDocumentRef struct {
	ID       string
	Path     string
	Client   *MockFirestoreClient
	CollName string
}

type MockDocumentSnapshot struct {
	Ref  *MockDocumentRef
	Data map[string]interface{}
}

type MockDocumentIterator struct {
	Docs      []*MockDocumentSnapshot
	Index     int
	Stopped   bool
	CollName  string
	Client    *MockFirestoreClient
	Query     MockQuery
}

func NewMockFirestoreClient() *MockFirestoreClient {
	return &MockFirestoreClient{
		Collections: make(map[string]*MockCollection),
	}
}

func (m *MockFirestoreClient) Collection(name string) *firestore.CollectionRef {
	// This is a placeholder - we'll use GetCollection wrapper
	return nil
}

func (m *MockFirestoreClient) GetMockCollection(name string) *MockCollection {
	if m.Collections[name] == nil {
		m.Collections[name] = &MockCollection{
			Documents: make(map[string]map[string]interface{}),
		}
	}
	return m.Collections[name]
}

func (m *MockCollection) AddDoc(ctx context.Context, id string, data map[string]interface{}) *MockDocumentRef {
	if m.Documents == nil {
		m.Documents = make(map[string]map[string]interface{})
	}
	m.Documents[id] = data
	return &MockDocumentRef{
		ID:       id,
		CollName: "",
		Client:   nil,
	}
}

func (m *MockCollection) GetDoc(id string) (*MockDocumentSnapshot, error) {
	if m.Documents == nil {
		return nil, errors.New("document not found")
	}
	doc, exists := m.Documents[id]
	if !exists {
		return nil, errors.New("document not found")
	}
	return &MockDocumentSnapshot{
		Ref: &MockDocumentRef{
			ID: id,
		},
		Data: doc,
	}, nil
}

func (m *MockCollection) DeleteDoc(id string) error {
	if m.Documents == nil {
		return errors.New("document not found")
	}
	if _, exists := m.Documents[id]; !exists {
		return errors.New("document not found")
	}
	delete(m.Documents, id)
	return nil
}

func (m *MockCollection) SetDoc(id string, data map[string]interface{}) error {
	if m.Documents == nil {
		m.Documents = make(map[string]map[string]interface{})
	}
	m.Documents[id] = data
	return nil
}

func (iter *MockDocumentIterator) Next() (*MockDocumentSnapshot, error) {
	if iter.Stopped || iter.Index >= len(iter.Docs) {
		return nil, iterator.Done
	}
	doc := iter.Docs[iter.Index]
	iter.Index++
	return doc, nil
}

func (iter *MockDocumentIterator) Stop() {
	iter.Stopped = true
}


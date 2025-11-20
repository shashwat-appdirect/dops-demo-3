package models

import "time"

type Speaker struct {
	ID        string    `json:"id" firestore:"-"`
	Name      string    `json:"name" firestore:"name"`
	Bio       string    `json:"bio" firestore:"bio"`
	ImageURL  string    `json:"imageUrl" firestore:"imageUrl"`
	LinkedIn  string    `json:"linkedIn,omitempty" firestore:"linkedIn,omitempty"`
	Twitter   string    `json:"twitter,omitempty" firestore:"twitter,omitempty"`
	CreatedAt time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" firestore:"updatedAt"`
}


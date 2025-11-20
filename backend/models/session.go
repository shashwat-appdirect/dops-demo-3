package models

import "time"

type Session struct {
	ID          string    `json:"id" firestore:"-"`
	Title       string    `json:"title" firestore:"title"`
	Description string    `json:"description" firestore:"description"`
	Time        string    `json:"time" firestore:"time"`
	SpeakerID   string    `json:"speakerId" firestore:"speakerId"`
	Speaker     *Speaker  `json:"speaker,omitempty" firestore:"-"`
	CreatedAt   time.Time `json:"createdAt" firestore:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt" firestore:"updatedAt"`
}


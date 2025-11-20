package db

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var Client *firestore.Client
var SubsetID string

func InitFirestore() error {
	ctx := context.Background()
	subsetID := os.Getenv("FIRESTORE_SUBSET_ID")
	if subsetID == "" {
		log.Fatal("FIRESTORE_SUBSET_ID environment variable is required")
	}
	SubsetID = subsetID

	var app *firebase.App
	var err error

	serviceAccountPath := os.Getenv("FIREBASE_SERVICE_ACCOUNT_PATH")
	if serviceAccountPath != "" {
		// Use service account file for local development
		log.Println("Using Firebase service account file:", serviceAccountPath)
		opt := option.WithCredentialsFile(serviceAccountPath)
		app, err = firebase.NewApp(ctx, nil, opt)
		if err != nil {
			return err
		}
	} else {
		// Use Application Default Credentials (ADC) for Cloud Run
		// Project ID is required when using ADC
		projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
		if projectID == "" {
			projectID = os.Getenv("GCP_PROJECT")
		}
		if projectID == "" {
			log.Fatal("GOOGLE_CLOUD_PROJECT or GCP_PROJECT environment variable is required when using Application Default Credentials")
		}
		
		log.Println("Using Application Default Credentials (ADC) with project:", projectID)
		config := &firebase.Config{
			ProjectID: projectID,
		}
		app, err = firebase.NewApp(ctx, config)
		if err != nil {
			return err
		}
	}

	Client, err = app.Firestore(ctx)
	if err != nil {
		return err
	}

	log.Println("Firestore initialized successfully")
	return nil
}

func GetCollection(collectionName string) *firestore.CollectionRef {
	// Use SUBSET_ID as parent document, then create subcollections
	parentDoc := Client.Collection("workshops").Doc(SubsetID)
	return parentDoc.Collection(collectionName)
}


package auth

import (
	"context"
	"fmt"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var FirebaseAuth *auth.Client

// NewFirebaseClient initializes a Firebase Auth client from inline JSON or a credentials file path.
func NewFirebaseClient(serviceAccountJSON, credentialsFile string) (*auth.Client, error) {
	var opt option.ClientOption

	if strings.TrimSpace(serviceAccountJSON) != "" {
		// Buat JSON valid: hapus newline di tengah string
		cleanJSON := strings.ReplaceAll(serviceAccountJSON, "\n", "\\n")
		opt = option.WithCredentialsJSON([]byte(cleanJSON))
	} else {
		if strings.TrimSpace(credentialsFile) == "" {
			credentialsFile = "config/firebase_service_account.json"
		}
		opt = option.WithCredentialsFile(credentialsFile)
	}

	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		return nil, fmt.Errorf("failed to init firebase app: %w", err)
	}

	client, err := app.Auth(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to init firebase auth: %w", err)
	}

	FirebaseAuth = client
	fmt.Println("🔥 Firebase Auth initialized")
	return client, nil
}

func InitFirebase() {
	if _, err := NewFirebaseClient(
		os.Getenv("FIREBASE_SERVICE_ACCOUNT_JSON"),
		os.Getenv("FIREBASE_CREDENTIALS_FILE"),
	); err != nil {
		panic(err.Error())
	}
}

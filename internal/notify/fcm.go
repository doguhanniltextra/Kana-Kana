package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"golang.org/x/oauth2"
	oauthjwt "golang.org/x/oauth2/jwt"
)

const fcmScope = "https://www.googleapis.com/auth/firebase.messaging"

// FCMSender sends Firebase Cloud Messaging HTTP v1 messages. Missing credentials
// intentionally disable delivery, which keeps local development self-contained.
type FCMSender struct {
	projectID string
	client    *http.Client
	logger    *slog.Logger
	dev       bool
}

// NewFCMSender builds an HTTP v1 sender from a service-account credentials file.
// The project ID can be omitted when it is present in the service-account file.
func NewFCMSender(projectID, credentialsFile string, development bool, logger *slog.Logger) (*FCMSender, error) {
	if logger == nil {
		logger = slog.Default()
	}
	s := &FCMSender{projectID: strings.TrimSpace(projectID), logger: logger, dev: development}
	if strings.TrimSpace(credentialsFile) == "" {
		return s, nil
	}
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("read FCM service account: %w", err)
	}
	var serviceAccount struct {
		ProjectID    string `json:"project_id"`
		PrivateKey   string `json:"private_key"`
		PrivateKeyID string `json:"private_key_id"`
		ClientEmail  string `json:"client_email"`
		TokenURI     string `json:"token_uri"`
	}
	if err := json.Unmarshal(data, &serviceAccount); err != nil {
		return nil, fmt.Errorf("parse FCM service account: %w", err)
	}
	if serviceAccount.ClientEmail == "" || serviceAccount.PrivateKey == "" || serviceAccount.TokenURI == "" {
		return nil, fmt.Errorf("FCM service account is missing client_email, private_key, or token_uri")
	}
	if s.projectID == "" {
		s.projectID = serviceAccount.ProjectID
	}
	if s.projectID == "" {
		return nil, fmt.Errorf("FCM project ID is required")
	}
	credentials := &oauthjwt.Config{
		Email:        serviceAccount.ClientEmail,
		PrivateKey:   []byte(serviceAccount.PrivateKey),
		PrivateKeyID: serviceAccount.PrivateKeyID,
		TokenURL:     serviceAccount.TokenURI,
		Scopes:       []string{fcmScope},
	}
	s.client = oauth2.NewClient(context.Background(), credentials.TokenSource(context.Background()))
	return s, nil
}

type fcmRequest struct {
	Message struct {
		Token        string            `json:"token"`
		Notification map[string]string `json:"notification"`
	} `json:"message"`
}

// Send delivers a notification to a device token. Empty tokens are always a no-op.
func (s *FCMSender) Send(ctx context.Context, fcmToken, title, body string) error {
	if strings.TrimSpace(fcmToken) == "" {
		return nil
	}
	if s == nil || s.client == nil || s.projectID == "" {
		if s != nil && s.dev {
			s.logger.Info("FCM disabled; notification logged", "title", title, "body", body)
			return nil
		}
		return fmt.Errorf("FCM is not configured")
	}
	var payload fcmRequest
	payload.Message.Token = fcmToken
	payload.Message.Notification = map[string]string{"title": title, "body": body}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode FCM message: %w", err)
	}
	url := "https://fcm.googleapis.com/v1/projects/" + s.projectID + "/messages:send"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create FCM request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("send FCM message: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("FCM returned %s: %s", resp.Status, strings.TrimSpace(string(message)))
	}
	return nil
}

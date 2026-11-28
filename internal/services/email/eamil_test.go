package email

import (
	"context"
	"rayaw-api/internal/config"
	"rayaw-api/internal/models"
	"testing"
)

func TestEmailService(t *testing.T) {
	cfg := config.Init()
	es, err := NewResendService(cfg.ResendApiKey, cfg.EmailFrom)

	if err != nil {
		t.Errorf("Expected no error, but got: %v", err)
	}

	msg := models.EmailMessage{
		To:      "kafuikwamedotse321@gmail.com",
		Subject: "Test",
		HTML:    "<h1 style='background-color: blue; color: white'>This test was successful!</h1>",
	}

	err = es.Send(context.Background(), &msg)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

}

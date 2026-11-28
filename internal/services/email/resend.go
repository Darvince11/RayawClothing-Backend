package email

import (
	"context"
	"errors"
	"rayaw-api/internal/models"

	"github.com/resend/resend-go/v4"
)

type ResendService struct {
	client *resend.Client
	sender string
}

func NewResendService(apiKey, sender string) (*ResendService, error) {
	if apiKey == "" {
		return nil, errors.New("no api key was provided")
	}
	if sender == "" {
		return nil, errors.New("no sender was provided")
	}
	return &ResendService{
		client: resend.NewClient(apiKey),
		sender: sender,
	}, nil
}

func (rs *ResendService) Send(ctx context.Context, email *models.EmailMessage) error {
	params := resend.SendEmailRequest{
		From:    rs.sender,
		To:      []string{email.To},
		Subject: email.Subject,
		Html:    email.HTML,
	}

	_, err := rs.client.Emails.SendWithContext(ctx, &params)
	if err != nil {
		return err
	}
	return nil
}

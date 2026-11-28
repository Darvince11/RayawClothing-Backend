package email

import (
	"context"
	"rayaw-api/internal/models"
)

type EmailService interface {
	Send(ctx context.Context, email *models.EmailMessage) error
}

package email

import (
	"context"
	"log"

	"pollavar-back/internal/core/ports"
)

type LogSender struct{}

func NewLogSender() LogSender {
	return LogSender{}
}

func (LogSender) SendPasswordReset(ctx context.Context, message ports.PasswordResetEmail) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	log.Printf("password reset email to=%q name=%q expires_at=%s reset_url=%s", message.ToEmail, message.ToName, message.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"), message.ResetURL)
	return nil
}

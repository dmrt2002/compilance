package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

const (
	TaskTypeSendEmail = "email:send"
)

type EmailPayload struct {
	To string `json:"to"`
}

func NewSendEmailTask(email string) (*asynq.Task, error) {
	payload, err := json.Marshal(EmailPayload{To: email})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal email payload: %w", err)
	}
	return asynq.NewTask(TaskTypeSendEmail, payload), nil
}

type EmailProcessor struct{}

func (p *EmailProcessor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var payload struct {
		To string `json:"to"`
	}
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %v", err)
	}

	// Use the context for logging or cancellation check
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		fmt.Printf("Sending email to %s\n", payload.To)
	}

	return nil
}

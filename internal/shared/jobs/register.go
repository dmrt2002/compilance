package jobs

import (
	"github.com/hibiken/asynq"
)

func RegisterAllJobs(mux *asynq.ServeMux) {
	// Register Email Job
	mux.HandleFunc(TaskTypeSendEmail, (&EmailProcessor{}).ProcessTask)

	// In future, add more jobs like:
	// mux.HandleFunc(TaskTypeWelcomeEmail, (&WelcomeEmailProcessor{}).ProcessTask)
}

package queue

import (
	"log"

	"github.com/hibiken/asynq"

	"github.com/ZethicTech/micro-influencer-manager/internal/shared/jobs"
)

func NewAsynqServer(redisAddr string) *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"default": 1,
			},
		},
	)
}

func StartAsynqWorker(server *asynq.Server) {
	mux := asynq.NewServeMux()

	// Central job registration
	jobs.RegisterAllJobs(mux)

	if err := server.Run(mux); err != nil {
		log.Fatalf("Asynq server failed: %v", err)
	}
}

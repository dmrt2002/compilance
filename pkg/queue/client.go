package queue

import (
	"encoding/json"
	"time"

	"github.com/hibiken/asynq"
)

func NewAsynqClient(redisAddr string) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
}

func EnqueueEmailTask(client *asynq.Client, to string) (*asynq.TaskInfo, error) {
	payload := map[string]interface{}{"to": to}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	task := asynq.NewTask("email:send", payloadBytes)

	return client.Enqueue(task, asynq.MaxRetry(5), asynq.Timeout(30*time.Second))
}

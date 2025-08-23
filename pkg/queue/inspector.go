package queue

import (
	"github.com/hibiken/asynq"
)

func NewAsynqInspector(redisAddr string) *asynq.Inspector {
	return asynq.NewInspector(asynq.RedisClientOpt{Addr: redisAddr})
}

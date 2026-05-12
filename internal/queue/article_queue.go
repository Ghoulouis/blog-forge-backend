package queue

import (
	"encoding/json"

	"blog-forge/internal/task"

	"github.com/hibiken/asynq"
)

type ArticleQueue struct {
	Client *asynq.Client
}

func NewArticleQueue(
	client *asynq.Client,
) *ArticleQueue {
	return &ArticleQueue{
		Client: client,
	}
}

func (q *ArticleQueue) EnqueueGenerateArticle(
	payload task.GenerateArticlePayload,
) error {

	data, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	job := asynq.NewTask(
		task.TypeGenerateArticle,
		data,
	)

	_, err = q.Client.Enqueue(job)

	return err
}

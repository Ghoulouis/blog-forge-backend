package task

type GenerateArticlePayload struct {
	ArticleID uint   `json:"article_id"`
	Title     string `json:"title"`
}

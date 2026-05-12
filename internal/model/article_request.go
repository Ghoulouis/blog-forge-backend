package model

type CreateArticleRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
	Excerpt string `json:"excerpt"`
}

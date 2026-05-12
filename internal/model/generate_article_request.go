package model

type GenerateArticleRequest struct {
	Title string `json:"title" binding:"required"`
}

package handler

import (
	"errors"
	"net/http"
	"strconv"

	"blog-forge/internal/model"
	"blog-forge/internal/service"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	ArticleService *service.ArticleService
}

func NewArticleHandler(
	articleService *service.ArticleService,
) *ArticleHandler {
	return &ArticleHandler{
		ArticleService: articleService,
	}
}

// CreateArticle godoc
// @Summary Create article
// @Tags articles
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreateArticleRequest true "Article payload"
// @Success 201 {object} map[string]interface{}
// @Router /articles [post]
func (h *ArticleHandler) Create(c *gin.Context) {
	var req model.CreateArticleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.MustGet("user_id").(uint)

	err := h.ArticleService.Create(userID, &req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "article created",
	})
}

// GetArticles godoc
// @Summary Get all articles
// @Tags articles
// @Produce json
// @Success 200 {array} model.Article
// @Router /articles [get]
func (h *ArticleHandler) FindAll(c *gin.Context) {
	articles, err := h.ArticleService.FindAll()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, articles)
}

// GetArticle godoc
// @Summary Get article by ID
// @Tags articles
// @Produce json
// @Param id path int true "Article ID"
// @Success 200 {object} model.Article
// @Router /articles/{id} [get]
func (h *ArticleHandler) FindByID(c *gin.Context) {
	idParam := c.Param("id")

	id64, err := strconv.ParseUint(idParam, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	article, err := h.ArticleService.FindByID(uint(id64))

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "article not found",
		})
		return
	}

	c.JSON(http.StatusOK, article)
}

// DeleteArticle godoc
// @Summary Delete article
// @Tags articles
// @Security BearerAuth
// @Produce json
// @Param id path int true "Article ID"
// @Success 200 {object} map[string]interface{}
// @Router /articles/{id} [delete]
func (h *ArticleHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")

	id64, err := strconv.ParseUint(idParam, 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	userID := c.MustGet("user_id").(uint)

	err = h.ArticleService.Delete(
		uint(id64),
		userID,
	)

	if err != nil {

		if errors.Is(err, model.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "forbidden",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "article deleted",
	})
}

// GenerateArticle godoc
// @Summary Generate AI article
// @Tags articles
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.GenerateArticleRequest true "Generate request"
// @Success 202 {object} map[string]interface{}
// @Router /articles/generate [post]
func (h *ArticleHandler) Generate(c *gin.Context) {
	var req model.GenerateArticleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.MustGet("user_id").(uint)

	err := h.ArticleService.Generate(
		userID,
		req.Title,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "article generation queued",
	})
}

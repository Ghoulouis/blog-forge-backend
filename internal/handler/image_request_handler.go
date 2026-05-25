package handler

import (
	"blog-forge/internal/model"
	"blog-forge/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type ImageRequestHandler struct {
	imageRequestService *service.ImageRequestService
}

func NewImageRequestHandler(
	imageRequestService *service.ImageRequestService,
) *ImageRequestHandler {
	return &ImageRequestHandler{
		imageRequestService: imageRequestService,
	}
}

// CreateImageRequest godoc
// @Summary Create image generation request
// @Tags image-requests
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.CreateImageRequest true "Create image generation request"
// @Success 202 {object} model.CreateImageRequestResponse
// @Router /image-requests [post]
func (h *ImageRequestHandler) CreateImageRequest(c *gin.Context) {
	var req model.CreateImageRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	userID, err := parseUserID(userIDValue)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id",
		})
		return
	}

	resp, err := h.imageRequestService.CreateImageRequest(
		c.Request.Context(),
		userID,
		req,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

func parseUserID(value any) (uint, error) {
	switch v := value.(type) {
	case uint:
		return v, nil
	case int:
		return uint(v), nil
	case int64:
		return uint(v), nil
	case float64:
		return uint(v), nil
	case string:
		id, err := strconv.ParseUint(v, 10, 64)
		return uint(id), err
	default:
		return 0, strconv.ErrSyntax
	}
}

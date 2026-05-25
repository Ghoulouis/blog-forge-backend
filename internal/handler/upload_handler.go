package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"blog-forge/internal/model"
	"blog-forge/internal/service"
)

type UploadHandler struct {
	uploadService *service.UploadService
}

func NewUploadHandler(uploadService *service.UploadService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
	}
}

// CreatePresignedUploadURLs godoc
// @Summary Create presigned URLs for image upload
// @Tags uploads
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body model.PresignUploadRequest true "Upload files metadata"
// @Success 200 {object} model.PresignUploadResponse
// @Router /uploads/presign [post]
func (h *UploadHandler) CreatePresignedUploadURLs(c *gin.Context) {
	var req model.PresignUploadRequest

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

	userID, ok := userIDValue.(uint)
	if !ok {
		fmt.Printf("Invalid user_id type: %T\n", userIDValue)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id ",
		})
		return
	}

	resp, err := h.uploadService.CreatePresignedUploadURLs(
		c.Request.Context(),
		strconv.FormatUint(uint64(userID), 10),
		req,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

package handler

import (
	"net/http"

	"blog-forge/internal/service"

	"github.com/gin-gonic/gin"
)

type CoinHandler struct {
	coinService *service.CoinService
}

func NewCoinHandler(coinService *service.CoinService) *CoinHandler {
	return &CoinHandler{coinService: coinService}
}

// ListPackages godoc
//
// @Summary      Lấy danh sách gói coin
// @Description  Trả về danh sách các gói coin đang hoạt động
// @Tags         Coin
// @Accept       json
// @Produce      json
// @Success      200 {array} model.CoinPackage
// @Failure      500 {object} model.ErrorResponse
// @Router       /coin-packages [get]
func (h *CoinHandler) ListPackages(c *gin.Context) {
	packages, err := h.coinService.ListPackages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, packages)
}

// GetMyWallet godoc
//
// @Summary      Lấy ví của user hiện tại
// @Description  Tự động tạo ví nếu user chưa có
// @Tags         Coin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} model.Wallet
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /wallet/me [get]
func (h *CoinHandler) GetMyWallet(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	wallet, err := h.coinService.GetOrCreateWallet(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, wallet)
}

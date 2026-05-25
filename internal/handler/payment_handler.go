package handler

import (
	"blog-forge/internal/model"
	"blog-forge/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

// CreateTopupOrder godoc
//
// @Summary      Tạo đơn top-up coin
// @Description  Tạo đơn top-up coin cho người dùng
// @Tags         Payment
// @Accept       json
// @Produce      json
// @Param        request body model.CreateTopupOrderRequest true "Thông tin đơn top-up"
// @Security      BearerAuth
// @Success      200 {array} model.CoinPackage
// @Failure      500 {object} model.ErrorResponse
// @Router       /payment/topup [post]
func (h *PaymentHandler) CreateTopupOrder(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	var req model.CreateTopupOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.paymentService.CreateTopupOrder(userID, req.CoinPackageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.CreateTopupOrderResponse{
		OrderID:            order.ID,
		OrderCode:          order.OrderCode,
		AmountVND:          order.AmountVND,
		CoinAmount:         order.CoinAmount,
		BonusCoin:          order.BonusCoin,
		PaymentDescription: "Nap coin Marketix AI " + order.OrderCode,
	})
}

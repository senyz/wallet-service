package handlers

import (
	"net/http"

	"wallet/internal/models"
	"wallet/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WalletHandler struct {
	service *service.WalletService
}

func NewWalletHandler(service *service.WalletService) *WalletHandler {
	return &WalletHandler{service: service}
}

func (h *WalletHandler) ProcessOperation(c *gin.Context) {
	var req models.WalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	err := h.service.ProcessOperation(req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "wallet not found" {
			status = http.StatusNotFound
		} else if err.Error() == "insufficient funds" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Operation completed successfully"})
}

func (h *WalletHandler) GetBalance(c *gin.Context) {
	walletIDStr := c.Param("WALLET_UUID")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid wallet ID format"})
		return
	}

	balance, err := h.service.GetBalance(walletID)
	if err != nil {
		if err.Error() == "wallet not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.WalletResponse{Balance: balance})
}

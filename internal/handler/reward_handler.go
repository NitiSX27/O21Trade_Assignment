package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nitishbhosle/stocky-assignment/internal/models"
	"github.com/nitishbhosle/stocky-assignment/internal/service"
)

type RewardHandler struct {
	Service *service.RewardService
}

func NewRewardHandler(service *service.RewardService) *RewardHandler {
	return &RewardHandler{
		Service: service,
	}
}

func (h *RewardHandler) CreateReward(c *gin.Context) {

	var req models.RewardRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid Request Body",
			"error":   err.Error(),
		})

		return
	}

	err := h.Service.CreateReward(req)

	if err != nil {

		status := http.StatusInternalServerError

		if errors.Is(err, service.ErrInvalidUserID) ||
			errors.Is(err, service.ErrInvalidQuantity) ||
			errors.Is(err, service.ErrInvalidRewardTime) {
			status = http.StatusBadRequest
		}

		if errors.Is(err, service.ErrUserNotFound) ||
			errors.Is(err, service.ErrStockNotFound) {
			status = http.StatusNotFound
		}

		c.JSON(status, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Reward Added Successfully",
	})
}

func (h *RewardHandler) GetTodayRewards(c *gin.Context) {

	userID := c.Param("userId")

	rewards, err := h.Service.GetTodayRewards(userID)

	if err != nil {
		status := http.StatusNotFound
		message := "User not found"

		if errors.Is(err, service.ErrInvalidUserID) {
			status = http.StatusBadRequest
			message = err.Error()
		}

		c.JSON(status, gin.H{
			"success": false,
			"message": message,
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(rewards),
		"data":    rewards,
	})
}

func (h *RewardHandler) GetHistoricalINR(c *gin.Context) {

	userID := c.Param("userId")

	res, err := h.Service.GetHistoricalINR(userID)

	if err != nil {
		status := http.StatusNotFound
		message := "User not found or error calculating value"

		if errors.Is(err, service.ErrInvalidUserID) {
			status = http.StatusBadRequest
			message = err.Error()
		}

		c.JSON(status, gin.H{
			"success": false,
			"message": message,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    res,
	})
}

func (h *RewardHandler) GetStats(c *gin.Context) {

	userID := c.Param("userId")

	res, err := h.Service.GetStats(userID)

	if err != nil {
		status := http.StatusNotFound
		message := "User not found or error fetching stats"

		if errors.Is(err, service.ErrInvalidUserID) {
			status = http.StatusBadRequest
			message = err.Error()
		}

		c.JSON(status, gin.H{
			"success": false,
			"message": message,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    res,
	})
}

func (h *RewardHandler) GetPortfolio(c *gin.Context) {

	userID := c.Param("userId")

	res, err := h.Service.GetPortfolio(userID)

	if err != nil {
		status := http.StatusNotFound
		message := "User not found or error fetching portfolio"

		if errors.Is(err, service.ErrInvalidUserID) {
			status = http.StatusBadRequest
			message = err.Error()
		}

		c.JSON(status, gin.H{
			"success": false,
			"message": message,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(res),
		"data":    res,
	})
}

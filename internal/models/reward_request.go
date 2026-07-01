package models

type RewardRequest struct {
	UserID     string `json:"userId" binding:"required"`
	Stock      string `json:"stock" binding:"required"`
	Quantity   string `json:"quantity" binding:"required"`
	RewardedAt string `json:"rewardedAt" binding:"required"`
}

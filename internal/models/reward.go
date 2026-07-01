package models

import "time"

type TodayReward struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId"`
	Stock      string    `json:"stock"`
	Quantity   string    `json:"quantity"`
	RewardedAt time.Time `json:"rewardedAt"`
}

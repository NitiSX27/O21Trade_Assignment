package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/nitishbhosle/stocky-assignment/internal/handler"
	"github.com/nitishbhosle/stocky-assignment/internal/repository"
	"github.com/nitishbhosle/stocky-assignment/internal/service"
)

func SetupRouter(db *sql.DB) *gin.Engine {

	router := gin.Default()

	healthHandler := handler.NewHealthHandler()

	rewardRepository := repository.NewRewardRepository(db)

	priceService := service.NewPriceService()

	rewardService := service.NewRewardService(rewardRepository, priceService)

	rewardHandler := handler.NewRewardHandler(rewardService)

	router.GET("/health", healthHandler.Health)

	router.POST("/reward", rewardHandler.CreateReward)

	router.GET("/today-stocks/:userId", rewardHandler.GetTodayRewards)

	router.GET("/historical-inr/:userId", rewardHandler.GetHistoricalINR)

	router.GET("/stats/:userId", rewardHandler.GetStats)

	router.GET("/portfolio/:userId", rewardHandler.GetPortfolio)

	return router
}

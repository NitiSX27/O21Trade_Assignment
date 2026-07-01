package main

import (
	"github.com/nitishbhosle/stocky-assignment/internal/config"
	"github.com/nitishbhosle/stocky-assignment/internal/database"
	"github.com/nitishbhosle/stocky-assignment/internal/logger"
	"github.com/nitishbhosle/stocky-assignment/internal/routes"
)

func main() {

	cfg := config.Load()

	log := logger.New(cfg.LogLevel)

	db, err := database.Connect(cfg)

	if err != nil {
		log.Fatal("Database Connection Failed")
	}

	defer db.Close()

	log.Info("Database Connected Successfully")

	router := routes.SetupRouter(db)

	log.Infof("%s Started on Port %s", cfg.AppName, cfg.Port)

	err = router.Run(":" + cfg.Port)

	if err != nil {
		log.Fatal(err)
	}
}

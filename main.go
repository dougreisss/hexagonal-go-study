package main

import (
	"hexagonal-go-study/adapter/input/routes"
	"hexagonal-go-study/config/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	logger.Info("Start app...")
	router := gin.Default()

	routes.InitRoutes(router)

	if err := router.Run(":8080"); err != nil {
		logger.Error("Error start app", err)
		return
	}

}

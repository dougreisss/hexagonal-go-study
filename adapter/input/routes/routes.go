package routes

import (
	"hexagonal-go-study/adapter/input/controller"
	"hexagonal-go-study/adapter/output/news_http"
	"hexagonal-go-study/application/service"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {

	newsClient := news_http.NewNewsClient()
	newsService := service.NewNewsService(newsClient)
	newsController := controller.NewNewsController(newsService)

	r.GET("/news", newsController.GetNews)

}

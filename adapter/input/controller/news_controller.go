package controller

import (
	"hexagonal-go-study/adapter/input/model/request"
	"hexagonal-go-study/adapter/input/model/response"
	"hexagonal-go-study/application/domain"
	"hexagonal-go-study/application/port/input"
	"hexagonal-go-study/config/logger"
	"hexagonal-go-study/config/validation"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

type newsController struct {
	newsUsecase input.NewsUsecase
}

func NewNewsController(newsUsecase input.NewsUsecase) *newsController {
	return &newsController{newsUsecase}
}

func (nc *newsController) GetNews(c *gin.Context) {

	logger.Info("Init GetNews")
	newsRequest := request.NewsRequest{}

	if err := c.ShouldBindQuery(&newsRequest); err != nil {
		logger.Error("Error trying to validate fields from request", err)
		errRest := validation.ValidateUserError(err)
		c.JSON(errRest.Code, errRest)
	}

	newsDomain := domain.NewsReqDomain{
		Subject: newsRequest.Subject,
		From:    newsRequest.From.Format("2006-01-02"),
	}

	newsResponseDomain, err := nc.newsUsecase.GetNewsService(newsDomain)
	if err != nil {
		logger.Error("Error trying to get news", err)
		errRest := validation.ValidateUserError(err)
		c.JSON(errRest.Code, errRest)
	}

	newsResponse := &response.NewsResponse{}
	copier.Copy(newsResponse, newsResponseDomain)

	c.JSON(http.StatusOK, newsResponse)
}

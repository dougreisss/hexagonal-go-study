package input

import (
	"hexagonal-go-study/application/domain"
	"hexagonal-go-study/config/rest_err"
)

type NewsUsecase interface {
	GetNewsService(domain.NewsReqDomain) (*domain.NewsDomain, *rest_err.RestErr)
}

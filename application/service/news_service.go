package service

import (
	"fmt"
	"hexagonal-go-study/application/domain"
	"hexagonal-go-study/application/port/output"
	"hexagonal-go-study/config/logger"
	"hexagonal-go-study/config/rest_err"
)

type newsService struct {
	newsPort output.NewsPort
}

func NewNewsService(newsPort output.NewsPort) *newsService {
	return &newsService{newsPort}
}

func (ns *newsService) GetNewsService(newsDomain domain.NewsReqDomain) (*domain.NewsDomain, *rest_err.RestErr) {
	logger.Info(fmt.Sprintf("Init GetNewsService, subject=%s, from=%s", newsDomain.Subject, newsDomain.From))

	newsDomainResponse, err := ns.newsPort.GetNewsPort(newsDomain)

	return newsDomainResponse, err
}

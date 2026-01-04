package output

import (
	"hexagonal-go-study/application/domain"
	"hexagonal-go-study/config/rest_err"
)

type NewsPort interface {
	GetNewsPort(domain.NewsReqDomain) (*domain.NewsDomain, *rest_err.RestErr)
}

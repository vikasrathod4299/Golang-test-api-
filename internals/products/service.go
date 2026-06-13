// Package products will handler products
package products

type Service interface{}

type service struct{}

func NewService() Service {
	return &service{}
}

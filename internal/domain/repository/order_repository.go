package repository

import "orders_ddd/internal/domain/model"

type OrderRepository interface {
	Save(order *model.Order) error
	FindByID(uid string) (*model.Order, error)
	FindAll() ([]*model.Order, error)
}

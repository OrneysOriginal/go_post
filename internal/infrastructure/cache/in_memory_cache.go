package cache

import "orders_ddd/internal/domain/model"

type Cache struct {
    orders map[string]*model.Order
}

func NewCache() *Cache {
    return &Cache{
        orders: make(map[string]*model.Order),
    }
}

func (c *Cache) Set(order *model.Order) {
    c.orders[string(order.OrderUID)] = order
}

func (c *Cache) Get(uid string) (*model.Order, bool) {
    order, exists := c.orders[uid]
    return order, exists
}

func (c *Cache) GetAll() map[string]*model.Order {
    return c.orders
}

func (c *Cache) Restore(orders []*model.Order) {
    for _, order := range orders {
        c.orders[string(order.OrderUID)] = order
    }
}
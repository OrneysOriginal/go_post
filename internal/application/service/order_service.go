package service

import (
	"log"
	"orders_ddd/internal/domain/model"
	"orders_ddd/internal/domain/repository"
	"orders_ddd/internal/infrastructure/cache"
)

type OrderService struct {
	repo  repository.OrderRepository
	cache *cache.Cache
}

func NewOrderService(repo repository.OrderRepository, cache *cache.Cache) *OrderService {
	return &OrderService{
		repo:  repo,
		cache: cache,
	}
}

func (s *OrderService) CreateOrder(order *model.Order) error {
	err := s.repo.Save(order)
	if err != nil {
		return err
	}
	s.cache.Set(order)
	return nil
}

func (s *OrderService) GetOrder(uid string) (*model.Order, error) {
    log.Printf("Getting order %s (cache first)", uid)
    
    if order, exists := s.cache.Get(uid); exists {
        log.Printf("Order %s found in cache", uid)
        return order, nil
    }

    log.Printf("Order %s not found in cache, searching in database", uid)
    
    order, err := s.repo.FindByID(uid)
    if err != nil {
        log.Printf("Error finding order %s in database: %v", uid, err)
        return nil, err
    }

    s.cache.Set(order)
    log.Printf("Order %s saved to cache", uid)

    return order, nil
}

func (s *OrderService) RestoreCache() error {
    log.Println("Restoring cache from database...")
    
    orders, err := s.repo.FindAll()
    if err != nil {
        log.Printf("Error restoring cache: %v", err)
        return err
    }

    log.Printf("Restoring %d orders to cache", len(orders))
    
    for _, order := range orders {
        s.cache.Set(order)
    }
    
    log.Printf("Cache restored with %d orders", len(orders))
    return nil
}

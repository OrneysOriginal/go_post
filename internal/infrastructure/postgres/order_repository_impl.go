package postgres

import (
	"database/sql"
	"fmt"
	"log"
	"orders_ddd/internal/domain/model"
	"orders_ddd/internal/domain/repository"

	"github.com/jmoiron/sqlx"
)

type orderRepo struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) repository.OrderRepository {
	return &orderRepo{db: db}
}

func (r *orderRepo) Save(order *model.Order) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}

	queryOrder := `INSERT INTO orders (order_uid, track_number, entry, locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard)
                   VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err = tx.Exec(queryOrder, order.OrderUID, order.TrackNumber, order.Entry, order.Locale, order.InternalSignature, order.CustomerID, order.DeliveryService, order.Shardkey, order.SmID, order.DateCreated, order.OofShard)
	if err != nil {
		tx.Rollback()
		return err
	}

	queryDelivery := `INSERT INTO deliveries (order_uid, name, phone, zip, city, address, region, email)
                      VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	d := order.Delivery
	_, err = tx.Exec(queryDelivery, order.OrderUID, d.Name, d.Phone, d.Zip, d.City, d.Address, d.Region, d.Email)
	if err != nil {
		tx.Rollback()
		return err
	}

	queryPayment := `INSERT INTO payments (order_uid, transaction, request_id, currency, provider, amount, payment_dt, bank, delivery_cost, goods_total, custom_fee)
                     VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	p := order.Payment
	_, err = tx.Exec(queryPayment, order.OrderUID, p.Transaction, p.RequestID, p.Currency, p.Provider, p.Amount, p.PaymentDt, p.Bank, p.DeliveryCost, p.GoodsTotal, p.CustomFee)
	if err != nil {
		tx.Rollback()
		return err
	}

	queryItem := `INSERT INTO items (order_uid, chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status)
                  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	for _, item := range order.Items {
		_, err = tx.Exec(queryItem, order.OrderUID, item.ChrtID, item.TrackNumber, item.Price, item.RID, item.Name, item.Sale, item.Size, item.TotalPrice, item.NmID, item.Brand, item.Status)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *orderRepo) FindByID(uid string) (*model.Order, error) {
	
    log.Printf("Searching for order %s in database", uid)
    
    var count int
    err := r.db.Get(&count, "SELECT COUNT(*) FROM orders")
    if err != nil {
        log.Printf("Error counting orders: %v", err)
    } else {
        log.Printf("Total orders in database: %d", count)
    }
    
    var uids []string
    err = r.db.Select(&uids, "SELECT order_uid FROM orders")
    if err != nil {
        log.Printf("Error fetching order UIDs: %v", err)
    } else {
        log.Printf("Available order UIDs: %v", uids)
    }
    
    var order model.Order
        queryOrder := `
        SELECT 
            order_uid, track_number, entry, locale, internal_signature,
            customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard
        FROM orders 
        WHERE order_uid = $1`
    log.Printf("Executing query: %s with param: %s", queryOrder, uid)
    
    err = r.db.Get(&order, queryOrder, uid)
    if err != nil {
        if err == sql.ErrNoRows {
            log.Printf("Order %s not found in orders table", uid)
            return nil, fmt.Errorf("order not found")
        }
        log.Printf("Database error for order %s: %v", uid, err)
        return nil, err
    }

    log.Printf("Found order: %+v", order)

	var delivery model.Delivery
  	queryDelivery := `
        SELECT 
            name, phone, zip, city, address, region, email
        FROM deliveries 
        WHERE order_uid = $1`
	err = r.db.Get(&delivery, queryDelivery, uid)
	if err != nil {
		return nil, err
	}
	order.Delivery = delivery

	var payment model.Payment
    queryPayment := `
        SELECT 
            transaction, request_id, currency, provider, amount,
            payment_dt, bank, delivery_cost, goods_total, custom_fee
        FROM payments 
        WHERE order_uid = $1`
	err = r.db.Get(&payment, queryPayment, uid)
	if err != nil {
		return nil, err
	}
	order.Payment = payment

	var items []model.Item
    queryItems := `
        SELECT 
            chrt_id, track_number, price, rid, name, sale,
            size, total_price, nm_id, brand, status
        FROM items 
        WHERE order_uid = $1`
	err = r.db.Select(&items, queryItems, uid)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return &order, nil
}

func (r *orderRepo) FindAll() ([]*model.Order, error) {
	var orderUIDs []string
	query := `SELECT order_uid FROM orders`
	err := r.db.Select(&orderUIDs, query)
	if err != nil {
		return nil, err
	}

	var orders []*model.Order
	for _, uid := range orderUIDs {
		order, err := r.FindByID(uid)
		if err != nil {
			log.Printf("Error fetching order %s: %v", uid, err)
			continue
		}
		orders = append(orders, order)
	}

	return orders, nil
}

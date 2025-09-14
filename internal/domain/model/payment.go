package model

import (
	"errors"
	"regexp"
	"time"
)

type transaction string
type request_id string
type currency string
type provider string
type amount int
type payment_dt int
type bank string
type delivery_cost int
type goods_total int
type custom_fee int

type Payment struct {
	Transaction  transaction   `db:"transaction" json:"transaction"`
	RequestID    request_id    `db:"request_id" json:"request_id"`
	Currency     currency      `db:"currency" json:"currency"`
	Provider     provider      `db:"provider" json:"provider"`
	Amount       amount        `db:"amount" json:"amount"`
	PaymentDt    payment_dt    `db:"payment_dt" json:"payment_dt"`
	Bank         bank          `db:"bank" json:"bank"`
	DeliveryCost delivery_cost `db:"delivery_cost" json:"delivery_cost"`
	GoodsTotal   goods_total   `db:"goods_total" json:"goods_total"`
	CustomFee    custom_fee    `db:"custom_fee" json:"custom_fee"`
}

func (t transaction) Validate() error {
	if len(t) == 0 {
		return errors.New("transaction ID cannot be empty")
	}
	uuidRegex := regexp.MustCompile(`^[a-z0-9]+$`)
	if !uuidRegex.MatchString(string(t)) {
		return errors.New("invalid transaction ID format")
	}
	return nil
}

func (r request_id) Validate() error {
	if len(r) == 0 {
		return errors.New("request ID cannot be empty")
	}
	return nil
}

func (c currency) Validate() error {
	validCurrencies := map[string]bool{
		"USD": true, "EUR": true, "RUB": true, "GBP": true, "JPY": true,
	}
	if !validCurrencies[string(c)] {
		return errors.New("invalid currency")
	}
	return nil
}

func (p provider) Validate() error {
	if len(p) == 0 {
		return errors.New("provider cannot be empty")
	}
	validProviders := map[string]bool{
		"VISA": true, "MasterCard": true, "PayPal": true, "SberPay": true,
	}
	if !validProviders[string(p)] {
		return errors.New("invalid payment provider")
	}
	return nil
}

func (a amount) Validate() error {
	if a <= 0 {
		return errors.New("amount must be positive")
	}
	return nil
}

func (p payment_dt) Validate() error {
	if int64(p) <= 0 {
		return errors.New("payment date must be positive")
	}
	if int64(p) > time.Now().Unix() {
		return errors.New("payment date cannot be in the future")
	}
	return nil
}

func (b bank) Validate() error {
	if len(b) == 0 {
		return errors.New("bank name cannot be empty")
	}
	return nil
}

func (d delivery_cost) Validate() error {
	if d < 0 {
		return errors.New("delivery cost cannot be negative")
	}
	return nil
}

func (g goods_total) Validate() error {
	if g <= 0 {
		return errors.New("goods total must be positive")
	}
	return nil
}

func (c custom_fee) Validate() error {
	if c < 0 {
		return errors.New("custom fee cannot be negative")
	}
	return nil
}

func (p *Payment) Validate() error {
	if err := p.Transaction.Validate(); err != nil {
		return err
	}
	if err := p.RequestID.Validate(); err != nil {
		return err
	}
	if err := p.Currency.Validate(); err != nil {
		return err
	}
	if err := p.Provider.Validate(); err != nil {
		return err
	}
	if err := p.Amount.Validate(); err != nil {
		return err
	}
	if err := p.PaymentDt.Validate(); err != nil {
		return err
	}
	if err := p.Bank.Validate(); err != nil {
		return err
	}
	if err := p.DeliveryCost.Validate(); err != nil {
		return err
	}
	if err := p.GoodsTotal.Validate(); err != nil {
		return err
	}
	if err := p.CustomFee.Validate(); err != nil {
		return err
	}
	return nil
}

func NewPayment(
	transactionVal string,
	requestIdVal string,
	currencyVal string,
	providerVal string,
	amountVal int,
	paymentDtVal int,
	bankVal string,
	deliveryCostVal int,
	goodsTotalVal int,
	customFeeVal int,
) (*Payment, error) {
	p := &Payment{
		Transaction:  transaction(transactionVal),
		RequestID:    request_id(requestIdVal),
		Currency:     currency(currencyVal),
		Provider:     provider(providerVal),
		Amount:       amount(amountVal),
		PaymentDt:    payment_dt(paymentDtVal),
		Bank:         bank(bankVal),
		DeliveryCost: delivery_cost(deliveryCostVal),
		GoodsTotal:   goods_total(goodsTotalVal),
		CustomFee:    custom_fee(customFeeVal),
	}

	if err := p.Validate(); err != nil {
		return nil, err
	}

	return p, nil
}

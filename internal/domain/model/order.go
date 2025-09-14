package model

import (
	"errors"
	"regexp"
	"time"
)

type orderUID string
type entry string
type locale string
type internalSignature string
type customerID string
type deliveryService string
type shardkey string
type smID int
type oofShard string

func (o orderUID) Validate() error {
	if len(o) == 0 {
		return errors.New("order UID cannot be empty")
	}
	uuidRegex := regexp.MustCompile(`^[a-z0-9]+$`)
	if !uuidRegex.MatchString(string(o)) {
		return errors.New("invalid order UID format")
	}
	return nil
}

func (e entry) Validate() error {
	if len(e) == 0 {
		return errors.New("entry cannot be empty")
	}
	return nil
}

func (l locale) Validate() error {
	if len(l) == 0 {
		return errors.New("locale cannot be empty")
	}
	validLocales := map[string]bool{
		"en": true, "ru": true, "es": true, "fr": true, "de": true,
	}
	if !validLocales[string(l)] {
		return errors.New("invalid locale")
	}
	return nil
}

func (c customerID) Validate() error {
	if len(c) == 0 {
		return errors.New("customer ID cannot be empty")
	}
	return nil
}

func (d deliveryService) Validate() error {
	if len(d) == 0 {
		return errors.New("delivery service cannot be empty")
	}
	return nil
}

func (s shardkey) Validate() error {
	if len(s) == 0 {
		return errors.New("shardkey cannot be empty")
	}
	return nil
}

func (s smID) Validate() error {
	if s <= 0 {
		return errors.New("sm_id must be positive")
	}
	return nil
}

func (o oofShard) Validate() error {
	if len(o) == 0 {
		return errors.New("oof shard cannot be empty")
	}
	return nil
}

type Order struct {
	OrderUID          orderUID          `db:"order_uid" json:"order_uid"`
	TrackNumber       trackNumber       `db:"track_number" json:"track_number"`
	Entry             entry             `db:"entry" json:"entry"`
	Delivery          Delivery          `json:"delivery"`
	Payment           Payment           `json:"payment"`
	Items             []Item            `json:"items"`
	Locale            locale            `db:"locale" json:"locale"`
	InternalSignature internalSignature `db:"internal_signature" json:"internal_signature"`
	CustomerID        customerID        `db:"customer_id" json:"customer_id"`
	DeliveryService   deliveryService   `db:"delivery_service" json:"delivery_service"`
	Shardkey          shardkey          `db:"shardkey" json:"shardkey"`
	SmID              smID              `db:"sm_id" json:"sm_id"`
	DateCreated       time.Time         `db:"date_created" json:"date_created"`
	OofShard          oofShard          `db:"oof_shard" json:"oof_shard"`
}

func (o *Order) Validate() error {
	if err := o.OrderUID.Validate(); err != nil {
		return err
	}
	if err := o.TrackNumber.Validate(); err != nil {
		return err
	}
	if err := o.Entry.Validate(); err != nil {
		return err
	}
	if err := o.Delivery.Validate(); err != nil {
		return err
	}
	if err := o.Payment.Validate(); err != nil {
		return err
	}
	for _, item := range o.Items {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	if err := o.Locale.Validate(); err != nil {
		return err
	}
	if err := o.CustomerID.Validate(); err != nil {
		return err
	}
	if err := o.DeliveryService.Validate(); err != nil {
		return err
	}
	if err := o.Shardkey.Validate(); err != nil {
		return err
	}
	if err := o.SmID.Validate(); err != nil {
		return err
	}
	if err := o.OofShard.Validate(); err != nil {
		return err
	}
	if o.DateCreated.IsZero() {
		return errors.New("date created cannot be zero")
	}
	if o.OrderUID == "" {
		return errors.New("order_uid is required")
	}
	if o.TrackNumber == "" {
		return errors.New("track_number is required")
	}
	if len(o.Items) == 0 {
		return errors.New("at least one item is required")
	}

	return nil
}

func NewOrder(
	orderUIDVal string,
	trackNumberVal string,
	entryVal string,
	deliveryVal Delivery,
	paymentVal Payment,
	itemsVal []Item,
	localeVal string,
	internalSignatureVal string,
	customerIDVal string,
	deliveryServiceVal string,
	shardkeyVal string,
	smIDVal int,
	dateCreatedVal time.Time,
	oofShardVal string,
) (*Order, error) {
	o := &Order{
		OrderUID:          orderUID(orderUIDVal),
		TrackNumber:       trackNumber(trackNumberVal),
		Entry:             entry(entryVal),
		Delivery:          deliveryVal,
		Payment:           paymentVal,
		Items:             itemsVal,
		Locale:            locale(localeVal),
		InternalSignature: internalSignature(internalSignatureVal),
		CustomerID:        customerID(customerIDVal),
		DeliveryService:   deliveryService(deliveryServiceVal),
		Shardkey:          shardkey(shardkeyVal),
		SmID:              smID(smIDVal),
		DateCreated:       dateCreatedVal,
		OofShard:          oofShard(oofShardVal),
	}

	if err := o.Validate(); err != nil {
		return nil, err
	}

	return o, nil
}

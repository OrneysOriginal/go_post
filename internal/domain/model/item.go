package model

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

type ID int
type RID string
type trackNumber string
type price int
type sale int
type size string
type totalPrice int
type brand string
type status int

type Item struct {
	ChrtID      ID          `db:"chrt_id" json:"chrt_id"`
	TrackNumber trackNumber `db:"track_number" json:"track_number"`
	Price       price       `db:"price" json:"price"`
	RID         RID         `db:"rid" json:"rid"`
	Name        name        `db:"name" json:"name"`
	Sale        sale        `db:"sale" json:"sale"`
	Size        size        `db:"size" json:"size"`
	TotalPrice  totalPrice  `db:"total_price" json:"total_price"`
	NmID        ID          `db:"nm_id" json:"nm_id"`
	Brand       brand       `db:"brand" json:"brand"`
	Status      status      `db:"status" json:"status"`
}

func (id ID) Validate() error {
	if id == 0 {
		return errors.New("ID must be non-zero")
	}
	return nil
}

func (tn trackNumber) Validate() error {
	s := string(tn)
	if utf8.RuneCountInString(s) < 5 {
		return errors.New("track number must be at least 5 characters long")
	}
	matched, _ := regexp.MatchString(`^[A-Za-z0-9\-_]+$`, s)
	if !matched {
		return errors.New("track number can only contain letters, numbers, hyphens and underscores")
	}
	return nil
}

func (p price) Validate() error {
	if p < 0 {
		return errors.New("price must be non-negative")
	}
	return nil
}

func (s sale) Validate() error {
	if s < 0 {
		return errors.New("sale must be non-negative")
	}
	return nil
}

func (sz size) Validate() error {
	s := string(sz)
	if s == "" {
		return errors.New("size cannot be empty")
	}
	matched, _ := regexp.MatchString(`^[0-9]+$`, s)
	if !matched {
		return errors.New("size can only contain numbers")
	}
	return nil
}

func (tp totalPrice) Validate() error {
	if tp < 0 {
		return errors.New("total price must be non-negative")
	}
	return nil
}

func (b brand) Validate() error {
	s := string(b)
	if s == "" {
		return errors.New("brand cannot be empty")
	}
	if utf8.RuneCountInString(s) > 100 {
		return errors.New("brand cannot exceed 100 characters")
	}
	matched, _ := regexp.MatchString(`^\w[A-Za-z0-9\-'\"\& ]+$`, s)
	if !matched {
		return errors.New("brand can only contain letters, numbers, hyphens, double quotes, ampersants and spaces")
	}
	return nil
}

func (r RID) Validate() error {
	if len(r) == 0 {
		return errors.New("order UID cannot be empty")
	}
	uuidRegex := regexp.MustCompile(`^[a-z0-9]+$`)
	if !uuidRegex.MatchString(string(r)) {
		return errors.New("invalid order UID format")
	}
	return nil
}

func (i *Item) Validate() error {
	if err := i.ChrtID.Validate(); err != nil {
		return fmt.Errorf("invalid ChrtID: %w", err)
	}
	if err := i.TrackNumber.Validate(); err != nil {
		return fmt.Errorf("invalid TrackNumber: %w", err)
	}
	if err := i.Price.Validate(); err != nil {
		return fmt.Errorf("invalid Price: %w", err)
	}
	if err := i.RID.Validate(); err != nil {
		return fmt.Errorf("invalid RID: %w", err)
	}
	if err := i.Name.Validate(); err != nil {
		return fmt.Errorf("invalid Name: %w", err)
	}
	if err := i.Sale.Validate(); err != nil {
		return fmt.Errorf("invalid Sale: %w", err)
	}
	if err := i.Size.Validate(); err != nil {
		return fmt.Errorf("invalid Size: %w", err)
	}
	if err := i.TotalPrice.Validate(); err != nil {
		return fmt.Errorf("invalid TotalPrice: %w", err)
	}
	if err := i.NmID.Validate(); err != nil {
		return fmt.Errorf("invalid NmID: %w", err)
	}
	if err := i.Brand.Validate(); err != nil {
		return fmt.Errorf("invalid Brand: %w", err)
	}
	return nil
}

func NewItem(
	chrtIDVal int,
	trackNumberVal string,
	priceVal int,
	rIDVal string,
	nameVal string,
	saleVal int,
	sizeVal string,
	totalPriceVal int,
	nmIDVal int,
	brandVal string,
	statusVal int,
) (*Item, error) {
	i := &Item{
		ChrtID:      ID(chrtIDVal),
		TrackNumber: trackNumber(trackNumberVal),
		Price:       price(priceVal),
		RID:         RID(rIDVal),
		Name:        name(nameVal),
		Sale:        sale(saleVal),
		Size:        size(sizeVal),
		TotalPrice:  totalPrice(totalPriceVal),
		NmID:        ID(nmIDVal),
		Brand:       brand(brandVal),
		Status:      status(statusVal),
	}
	if err := i.Validate(); err != nil {
		return nil, fmt.Errorf("ошибка валидации данных товара: %w", err)
	}
	return i, nil
}

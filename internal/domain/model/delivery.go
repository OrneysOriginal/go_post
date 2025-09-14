package model

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

type name string
type phone string
type zip string
type city string
type address string
type region string
type email string

type Delivery struct {
	Name    name    `db:"name" json:"name"`
	Phone   phone   `db:"phone" json:"phone"`
	Zip     zip     `db:"zip" json:"zip"`
	City    city    `db:"city" json:"city"`
	Address address `db:"address" json:"address"`
	Region  region  `db:"region" json:"region"`
	Email   email   `db:"email" json:"email"`
}

func (n name) Validate() error {
	if utf8.RuneCountInString(string(n)) < 2 {
		return errors.New("имя должно содержать минимум 2 символа")
	}
	if utf8.RuneCountInString(string(n)) > 50 {
		return errors.New("имя не должно превышать 50 символов")
	}

	match, _ := regexp.MatchString(`^[a-zA-Zа-яА-ЯёЁ\s\-]+$`, string(n))
	if !match {
		return errors.New("имя может содержать только буквы, пробелы и дефисы")
	}

	return nil
}

func (p phone) Validate() error {
	re := `^(\+?7|8)?[\s\-]?\(?[489][0-9]{2}\)?[\s\-]?[0-9]{3}[\s\-]?[0-9]{2}[\s\-]?[0-9]{2}$`
	match, _ := regexp.MatchString(re, string(p))

	if !match {
		return errors.New("некорректный номер телефона")
	}

	return nil
}

func (z zip) Validate() error {
	if len(string(z)) != 6 {
		return errors.New("почтовый индекс должен содержать 6 цифр")
	}

	match, _ := regexp.MatchString(`^\d{6}$`, string(z))
	if !match {
		return errors.New("почтовый индекс должен содержать только цифры")
	}

	return nil
}

func (c city) Validate() error {
	if utf8.RuneCountInString(string(c)) < 2 {
		return errors.New("название города должно содержать минимум 2 символа")
	}
	if utf8.RuneCountInString(string(c)) > 50 {
		return errors.New("название города не должно превышать 50 символов")
	}

	match, _ := regexp.MatchString(`^[a-zA-Zа-яА-ЯёЁ\s\-]+$`, string(c))
	if !match {
		return errors.New("название города может содержать только буквы, пробелы и дефисы")
	}

	return nil
}

func (a address) Validate() error {
	if utf8.RuneCountInString(string(a)) < 5 {
		return errors.New("адрес должен содержать минимум 5 символов")
	}
	if utf8.RuneCountInString(string(a)) > 100 {
		return errors.New("адрес не должен превышать 100 символов")
	}

	match, _ := regexp.MatchString(`^[a-zA-Zа-яА-ЯёЁ0-9\s\-\.,/]+$`, string(a))
	if !match {
		return errors.New("адрес содержит недопустимые символы")
	}

	return nil
}

func (r region) Validate() error {
	if utf8.RuneCountInString(string(r)) < 3 {
		return errors.New("название региона должно содержать минимум 3 символа")
	}
	if utf8.RuneCountInString(string(r)) > 50 {
		return errors.New("название региона не должно превышать 50 символов")
	}

	match, _ := regexp.MatchString(`^[a-zA-Zа-яА-ЯёЁ\s\-]+$`, string(r))
	if !match {
		return errors.New("название региона может содержать только буквы, пробелы и дефисы")
	}

	return nil
}

func (e email) Validate() error {
	if utf8.RuneCountInString(string(e)) > 254 {
		return errors.New("email не должен превышать 254 символа")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(string(e)) {
		return errors.New("неверный формат email")
	}

	return nil
}

func (d *Delivery) Validate() error {
	if err := d.Name.Validate(); err != nil {
		return fmt.Errorf("неверное имя: %w", err)
	}
	if err := d.Phone.Validate(); err != nil {
		return fmt.Errorf("неверный телефон: %w", err)
	}
	if err := d.Zip.Validate(); err != nil {
		return fmt.Errorf("неверный почтовый индекс: %w", err)
	}
	if err := d.City.Validate(); err != nil {
		return fmt.Errorf("неверный город: %w", err)
	}
	if err := d.Address.Validate(); err != nil {
		return fmt.Errorf("неверный адрес: %w", err)
	}
	if err := d.Region.Validate(); err != nil {
		return fmt.Errorf("неверный регион: %w", err)
	}
	if err := d.Email.Validate(); err != nil {
		return fmt.Errorf("неверный email: %w", err)
	}

	return nil
}

func NewDelivery(
	nameVal string,
	phoneVal string,
	zipVal string,
	cityVal string,
	addressVal string,
	regionVal string,
	emailVal string,
) (*Delivery, error) {
	d := &Delivery{
		Name:    name(nameVal),
		Phone:   phone(phoneVal),
		Zip:     zip(zipVal),
		City:    city(cityVal),
		Address: address(addressVal),
		Region:  region(regionVal),
		Email:   email(emailVal),
	}

	if err := d.Validate(); err != nil {
		return nil, fmt.Errorf("ошибка валидации данных доставки: %w", err)
	}

	return d, nil
}

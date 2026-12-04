package product_repo

import (
	"errors"
	"fmt"
)

type Field int

const (
	FieldPrice  Field = iota // 0
	FieldStock               // 1
	FieldStatus              // 2
)

type Status string

const (
	StatusActive     Status = "ACTIVE"
	StatusInactive   Status = "INACTIVE"
	StatusOutOfStock Status = "OUT_OF_STOCK"
)

var (
	ErrNegativePrice = errors.New("price cannot be negative")
	ErrNegativeStock = errors.New("stock cannot be negative")
	ErrInvalidStatus = errors.New("invalid product status")

	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
	ErrNotEnoughStock  = errors.New("not enough stock")

	ErrProductHasStock   = errors.New("product still has stock")
	ErrProductHasNoStock = errors.New("cannot activate product without stock")
)

type ChangeTracker struct {
	dirty map[Field]interface{}
}

func (c *ChangeTracker) Track(field Field, value interface{}) {
	if c.dirty == nil {
		c.dirty = make(map[Field]interface{})
	}
	c.dirty[field] = value
}

func (c *ChangeTracker) Dirty(field Field) bool {
	_, ok := c.dirty[field]
	return ok
}

type ProductID string
type Product struct {
	id      ProductID
	name    string
	price   int64
	stock   int
	status  Status
	tracker ChangeTracker
}

func NewProduct(id ProductID, name string, price int64, stock int) (*Product, error) {
	if price < 0 {

		return nil, ErrNegativePrice
	}
	if stock < 0 {
		return nil, ErrNegativeStock
	}

	p := &Product{
		id:     id,
		name:   name,
		price:  price,
		stock:  stock,
		status: StatusActive,
	}

	if stock == 0 {
		p.status = StatusOutOfStock
	}
	return p, nil
}

func (p *Product) ID() ProductID  { return p.id }
func (p *Product) Name() string   { return p.name }
func (p *Product) Price() int64   { return p.price }
func (p *Product) Stock() int     { return p.stock }
func (p *Product) Status() Status { return p.status }

func (p *Product) IsDirty(field Field) bool {
	return p.tracker.Dirty(field)
}

func (p *Product) UpdatePrice(newPrice int64) error {
	if newPrice < 0 {
		return ErrNegativePrice
	}
	if p.price == newPrice {
		return nil
	}
	p.price = newPrice
	p.tracker.Track(FieldPrice, newPrice)
	return nil
}

func (p *Product) UpdateStatus(newStatus Status) error {
	switch newStatus {
	case StatusActive, StatusInactive:
		if p.stock == 0 {
			return ErrProductHasNoStock
		}
	case StatusOutOfStock:
		if p.stock > 0 {
			return ErrProductHasStock
		}
	default:
		return ErrInvalidStatus
	}
	if p.status == newStatus {
		return nil
	}

	p.status = newStatus
	p.tracker.Track(FieldStatus, p.status)

	return nil
}

func (p *Product) DecreaseStock(quantity int) error {
	if quantity <= 0 {
		return fmt.Errorf("%w: got %d", ErrInvalidQuantity, quantity)
	}

	if p.stock < quantity {
		return fmt.Errorf("%w: available %d, requested %d", ErrNotEnoughStock, p.stock, quantity)
	}

	p.stock -= quantity

	p.tracker.Track(FieldStock, p.stock)

	if p.stock == 0 && p.status != StatusOutOfStock {
		p.status = StatusOutOfStock
		p.tracker.Track(FieldStatus, p.status)
	}
	return nil
}

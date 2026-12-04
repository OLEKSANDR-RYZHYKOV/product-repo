package product_repo

import (
	"errors"
	"testing"
)

func TestNewProduct(t *testing.T) {
	p, err := NewProduct("1", "Laptop", 100000, 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.ID() != "1" {
		t.Errorf("expected ID 1, got %s", p.ID())
	}

	if p.Name() != "Laptop" {
		t.Errorf("expected name Laptop, got %s", p.Name())
	}

	if p.Price() != 100000 {
		t.Errorf("expected price 100000, got %d", p.Price())
	}

	if p.Stock() != 10 {
		t.Errorf("expected stock 10, got %d", p.Stock())
	}

	if p.Status() != StatusActive {
		t.Errorf("expected status ACTIVE, got %s", p.Status())
	}

	if p.IsDirty(FieldPrice) {
		t.Error("new product price should not be dirty")
	}

	if p.IsDirty(FieldStock) {
		t.Error("new product stock should not be dirty")
	}

	if p.IsDirty(FieldStatus) {
		t.Error("new product status should not be dirty")
	}
}

func TestNewProductOutOfStock(t *testing.T) {
	p, err := NewProduct("2", "Mouse", 5000, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.Status() != StatusOutOfStock {
		t.Errorf("expected status OUT_OF_STOCK, got %s", p.Status())
	}
}

func TestNewProductNegativePrice(t *testing.T) {
	_, err := NewProduct("3", "Keyboard", -100, 5)

	if !errors.Is(err, ErrNegativePrice) {
		t.Errorf("expected ErrNegativePrice, got %v", err)
	}
}

func TestNewProductNegativeStock(t *testing.T) {
	_, err := NewProduct("4", "Monitor", 20000, -1)

	if !errors.Is(err, ErrNegativeStock) {
		t.Errorf("expected ErrNegativeStock, got %v", err)
	}
}

func TestUpdatePrice(t *testing.T) {
	p, err := NewProduct("1", "Laptop", 100000, 10)
	if err != nil {
		t.Fatal(err)
	}

	err = p.UpdatePrice(120000)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.Price() != 120000 {
		t.Errorf("expected price 120000, got %d", p.Price())
	}

	if !p.IsDirty(FieldPrice) {
		t.Error("expected FieldPrice to be dirty")
	}

	err = p.UpdatePrice(120000)
	if err != nil {
		t.Fatalf("expected no error for unchanged price, got %v", err)
	}

	if p.Price() != 120000 {
		t.Errorf("price should remain 120000, got %d", p.Price())
	}

	err = p.UpdatePrice(-50)
	if !errors.Is(err, ErrNegativePrice) {
		t.Errorf("expected ErrNegativePrice, got %v", err)
	}

	if p.Price() != 120000 {
		t.Errorf("price should not change on error, got %d", p.Price())
	}
}

func TestDecreaseStock(t *testing.T) {
	p, err := NewProduct("1", "Laptop", 100000, 10)
	if err != nil {
		t.Fatal(err)
	}

	err = p.DecreaseStock(3)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.Stock() != 7 {
		t.Errorf("expected stock 7, got %d", p.Stock())
	}

	if !p.IsDirty(FieldStock) {
		t.Error("expected FieldStock to be dirty")
	}

	if p.IsDirty(FieldStatus) {
		t.Error("status should not be dirty while stock is greater than zero")
	}

	err = p.DecreaseStock(0)
	if !errors.Is(err, ErrInvalidQuantity) {
		t.Errorf("expected ErrInvalidQuantity, got %v", err)
	}

	err = p.DecreaseStock(-5)
	if !errors.Is(err, ErrInvalidQuantity) {
		t.Errorf("expected ErrInvalidQuantity, got %v", err)
	}

	err = p.DecreaseStock(100)
	if !errors.Is(err, ErrNotEnoughStock) {
		t.Errorf("expected ErrNotEnoughStock, got %v", err)
	}

	if p.Stock() != 7 {
		t.Errorf("stock should remain 7 after failed operations, got %d", p.Stock())
	}

	err = p.DecreaseStock(7)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.Stock() != 0 {
		t.Errorf("expected stock 0, got %d", p.Stock())
	}

	if p.Status() != StatusOutOfStock {
		t.Errorf("expected status OUT_OF_STOCK, got %s", p.Status())
	}

	if !p.IsDirty(FieldStatus) {
		t.Error("expected FieldStatus to be dirty")
	}
}

func TestUpdateStatus(t *testing.T) {
	p, err := NewProduct("1", "Laptop", 100000, 10)
	if err != nil {
		t.Fatal(err)
	}

	err = p.UpdateStatus(StatusInactive)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.Status() != StatusInactive {
		t.Errorf("expected status INACTIVE, got %s", p.Status())
	}

	if !p.IsDirty(FieldStatus) {
		t.Error("expected FieldStatus to be dirty")
	}

	err = p.UpdateStatus(StatusActive)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.Status() != StatusActive {
		t.Errorf("expected status ACTIVE, got %s", p.Status())
	}

	err = p.UpdateStatus("UNKNOWN")
	if !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("expected ErrInvalidStatus, got %v", err)
	}

	if p.Status() != StatusActive {
		t.Errorf("status should remain ACTIVE, got %s", p.Status())
	}

	err = p.UpdateStatus(StatusOutOfStock)
	if !errors.Is(err, ErrProductHasStock) {
		t.Errorf("expected ErrProductHasStock, got %v", err)
	}

	if p.Status() != StatusActive {
		t.Errorf("status should remain ACTIVE, got %s", p.Status())
	}
}

func TestUpdateStatusWithoutStock(t *testing.T) {
	p, err := NewProduct("2", "Mouse", 5000, 0)
	if err != nil {
		t.Fatal(err)
	}

	err = p.UpdateStatus(StatusActive)
	if !errors.Is(err, ErrProductHasNoStock) {
		t.Errorf("expected ErrProductHasNoStock, got %v", err)
	}

	err = p.UpdateStatus(StatusInactive)
	if !errors.Is(err, ErrProductHasNoStock) {
		t.Errorf("expected ErrProductHasNoStock, got %v", err)
	}

	if p.Status() != StatusOutOfStock {
		t.Errorf("status should remain OUT_OF_STOCK, got %s", p.Status())
	}
}

func TestUpdateStatusSameValue(t *testing.T) {
	p, err := NewProduct("1", "Laptop", 100000, 10)
	if err != nil {
		t.Fatal(err)
	}

	err = p.UpdateStatus(StatusActive)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if p.IsDirty(FieldStatus) {
		t.Error("status should not be dirty when value has not changed")
	}
}

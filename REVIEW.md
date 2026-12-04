## Buggy Code - Find and Fix

```go
type Product struct {
    ID     string
    Name   string
    Price  float64
    Stock  int
    Status string
}

func (p *Product) DecreaseStock(ctx context.Context, quantity int) error {
    if p.Stock < quantity {
        return errors.New("not enough")
    }

    p.Stock = p.Stock - quantity

    if p.Stock == 0 {
        p.Status = "OUT_OF_STOCK"
    }

    log.Printf("Stock decreased for product %s", p.ID)
    return nil
}

func (p *Product) ApplyDiscount(percent float64) {
    p.Price = p.Price * (1 - percent/100)
}
```

## Issue 1: [Using float64 for money]
- Line: 4
- Problem: `Price - float64` - Leads to rounding errors.
- Fix:  Use `int64` - For prices in cents.

## Issue 2: [Public structural elements]
- Line: 1-6
- Problem: The fields  `ID`, `Name`, `Price`, `Stock`, `Status` - These fields are public, which violates domain encapsulation.
- Fix: Make fields private and add access methods (Getters).

## Issue 3: [Excessive context.Context]
- Line: 9
- Problem: `DecreaseStock(ctx context.Context, ...)` - The context.Context parameter is unused in the method.
- Fix: Remove parameter `ctx`.

## Issue 4: [Not processed correctly.]
- Line: 10
- Problem: There is no check for a negative or zero quantity.
- Fix: Add a check `if quantity <= 0 { return error }`.

## Issue 5: [Status embedded in the code]
- Line: 17
- Problem: `p.Status = "OUT_OF_STOCK"`
- Fix: Use a typed constant `Status`

## Issue 6: ["Logging in the Domain Layer"]
- Line: 20
- Problem: `log.Printf(...)` - The domain entity uses logging, which is prohibited by the task requirements.
- Fix: Remove logging from the domain entity. Implement logging at the application or infrastructure layer.

## Issue 7: [ApplyDiscount - Not enough checks]
- Line: 22-24
- Problem: Remove checks for 0 and for a negative price
- Fix: Add validation and check that the price is not negative. It is better to use `int64` and perform calculations in cents.

## Issue 8: [ApplyDiscount - Not enough checks]
- Line: 22-24
- Problem: Remove checks for 0 and for a negative price
- Fix: Add validation and check that the price is not negative. It is better to use `int64` and perform calculations in cents.
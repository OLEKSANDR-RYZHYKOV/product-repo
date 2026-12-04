# ANSWERS.md

### **Q1:** Look at your `DecreaseStock` implementation. If someone calls `DecreaseStock(0)`, what happens? Is this correct behavior? Write your answer and explain why.

---

1. The call `DecreaseStock(0)` returns `ErrInvalidQuantity` because, before modifying the stock level, the method checks whether the specified quantity is less than or equal to zero.

2. This is the correct behavior, as the quantity must be greater than zero. Decreasing stock by an amount less than or equal to zero is invalid, and rejecting such a request helps avoid unnecessary operations.

---

### **Q2:** The buggy code above uses `float64` for Price. Why is this problematic? Give a specific calculation example that would fail.

---
Using the `float64` type for prices is unacceptable because floating-point numbers cannot accurately represent certain decimal values. This can lead to rounding errors in financial calculations.

Example:

```go
price := 19.99  // $19.99
discounted := price * 0.9
fmt.Println(discounted) // 17.991000000000003, not 17.99
```
The expected result is — 17.99, but Go returns 17.991000000000003

Therefore, it is better to use the `int64` type, representing the amount in the smallest currency units (for example, in cents)—this avoids issues related to the precision of floating-point numbers.

---

### **Q3:** Why does the ChangeTracker use `Track()` explicitly instead of automatically detecting changes by comparing old vs new values?

---
The `Track()` method is used explicitly to indicate exactly which fields have been modified during an operation.
Automatically comparing old and new values require storing the object's previous state and checking every individual field.
Explicit tracking is simpler and more efficient, as it captures only intentional changes. Furthermore, it allows the repository to update only the modified fields in the database, rather than the entire object (for example, a product).
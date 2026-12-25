package domain

import "github.com/shopspring/decimal"

// StockBalance derives the current stock from the append-only transactions.
// No stored balance column exists; every client and the server compute the
// same sum.
func StockBalance(txs []StockTransaction) decimal.Decimal {
	total := decimal.Zero
	for _, tx := range txs {
		total = total.Add(tx.Delta)
	}
	return total
}

// CanApply reports whether applying delta would keep the derived balance
// non-negative.
func CanApply(txs []StockTransaction, delta decimal.Decimal) bool {
	return StockBalance(txs).Add(delta).GreaterThanOrEqual(decimal.Zero)
}

// ApplyStock validates and applies a delta. It never mutates txs; callers
// append the transaction after this succeeds.
func ApplyStock(txs []StockTransaction, delta decimal.Decimal) (decimal.Decimal, error) {
	next := StockBalance(txs).Add(delta)
	if next.IsNegative() {
		return decimal.Zero, ErrStockNegative
	}
	return next, nil
}

// IsStockKindValid reports whether k is a known transaction kind.
func IsStockKindValid(k StockKind) bool {
	switch k {
	case StockDose, StockRestock, StockAdjust, StockExpire:
		return true
	}
	return false
}

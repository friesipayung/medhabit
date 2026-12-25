package domain

import "errors"

// ErrValidation is wrapped by every validation failure so callers can map it
// to a 400 response without parsing prose.
var ErrValidation = errors.New("validasi")

// ErrStockNegative is returned when a stock mutation would make the derived
// balance negative.
var ErrStockNegative = errors.New("stok tidak boleh negatif")

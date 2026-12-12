package model

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

// Decimal is a NUMERIC value kept as its exact decimal text (e.g. "3500.00") and written
// to JSON as a number, like Java's BigDecimal.
type Decimal string

func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("null"), nil
	}
	return []byte(d), nil
}

func (d *Decimal) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	if s == "null" || s == "" {
		*d = ""
		return nil
	}
	if _, ok := new(big.Rat).SetString(s); !ok {
		return fmt.Errorf("invalid decimal %q", s)
	}
	*d = Decimal(s)
	return nil
}

// Sign returns -1, 0 or +1.
func (d Decimal) Sign() int {
	r, ok := new(big.Rat).SetString(string(d))
	if !ok {
		return 0
	}
	return r.Sign()
}

var _ json.Marshaler = Decimal("")

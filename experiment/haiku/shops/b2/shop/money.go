package shop

import (
	"fmt"
	"math/big"
)

// money writes an amount in cents as the shop does: 1200.00, 0.05.
func money(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

// mulDiv is a*b/d rounded to the nearest whole number, a half up. The numbers a and b are nothing or more,
// and d is above 0. It does not overflow, as a*b can be larger than an int.
func mulDiv(a, b, d int) int {
	n := new(big.Int).Mul(big.NewInt(int64(a)), big.NewInt(int64(b)))
	n.Mul(n, big.NewInt(2))
	n.Add(n, big.NewInt(int64(d)))
	n.Quo(n, big.NewInt(2*int64(d)))
	return int(n.Int64())
}

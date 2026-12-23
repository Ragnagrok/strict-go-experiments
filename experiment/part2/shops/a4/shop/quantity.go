package shop

import (
	"fmt"
	"strings"
)

// quantity is a number of thousandths of what a product is sold by.
type quantity int64

// one is a whole unit, or a kilo.
const one quantity = 1000

func (q quantity) isWhole() bool { return q%one == 0 }

// String has no decimals that say nothing.
func (q quantity) String() string {
	if q.isWhole() {
		return fmt.Sprint(int64(q / one))
	}
	return strings.TrimRight(fmt.Sprintf("%d.%03d", q/one, q%one), "0")
}

// measure is what a product is sold by, which never changes.
type measure string

const (
	unit measure = "unit"
	kilo measure = "kilo"
)

// write is how a quantity of what is sold so is written.
func (m measure) write(q quantity) string {
	if m == kilo {
		return q.String() + " kg"
	}
	return q.String()
}

// notSoldSo is the error of using a product as if it was not sold by this.
func (m measure) notSoldSo(sku string) error { return fmt.Errorf("%s is sold by the %s", sku, m) }

// check says if there can be that quantity of the product, which is sold by this.
func (m measure) check(sku string, q quantity) error {
	if m == unit && !q.isWhole() {
		return m.notSoldSo(sku)
	}
	return nil
}

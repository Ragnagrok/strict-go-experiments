package shop

import (
	"fmt"
	"strings"
)

// Quantity is in thousandths, of a unit or of a kilo.
type Quantity int

const one Quantity = 1000

func (q Quantity) isWhole() bool { return q%one == 0 }

// String has no decimals that say nothing.
func (q Quantity) String() string {
	text := fmt.Sprintf("%d.%03d", int(q/one), int(q%one))
	return strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
}

// Measure is what a product is sold by, as it is written.
type Measure string

const (
	ByUnit Measure = "unit"
	ByKilo Measure = "kilo"
)

// write is a quantity of what is sold so.
func (m Measure) write(q Quantity) string {
	switch m {
	case ByUnit:
		return q.String()
	case ByKilo:
		return q.String() + " kg"
	default:
		panic(fmt.Sprintf("no such measure: %s", string(m)))
	}
}

func (p *product) wrongMeasure() error { return fmt.Errorf("%s is sold by the %s", p.sku, p.sold) }

// checkQuantity is for each QTY of a command.
func (p *product) checkQuantity(q Quantity) error {
	if p.sold == ByUnit && !q.isWhole() {
		return p.wrongMeasure()
	}
	return nil
}

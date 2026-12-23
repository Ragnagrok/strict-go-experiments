package shop

import "fmt"

// Terms are what a product is called and costs, at some moment, and the tax on it.
type Terms struct {
	Name  string
	Price Money // without the tax
	Tax   Percent
}

// amount is how much there is of a product, in a warehouse or in all of them.
type amount struct {
	present  Quantity // with the reserved ones
	reserved Quantity
}

func (a amount) free() Quantity { return a.present - a.reserved }

func (a amount) plus(b amount) amount {
	return amount{present: a.present + b.present, reserved: a.reserved + b.reserved}
}

// write gives the amount of a product of this measure.
func (a amount) write(m Measure) string {
	if a.reserved == 0 {
		return m.write(a.present)
	}
	return fmt.Sprintf("%s (%s reserved)", m.write(a.present), m.write(a.reserved))
}

type product struct {
	sku     string
	measure Measure            // always the same
	terms   Terms              // those of today
	bulk    map[Quantity]Money // the price of a unit or a kilo, from that quantity on
	in      map[string]amount  // by warehouse; one that is not here has none
}

func newProduct(sku string, measure Measure, terms Terms) *product {
	return &product{sku: sku, measure: measure, terms: terms, bulk: map[Quantity]Money{}, in: map[string]amount{}}
}

// soldBy is the error of giving a product a measure that it does not have.
func (p *product) soldBy() error { return fmt.Errorf("%s is sold by the %s", p.sku, p.measure) }

// allows is an error if there cannot be this quantity of the product.
func (p *product) allows(q Quantity) error {
	if p.measure == ByUnit && !q.isWhole() {
		return p.soldBy()
	}
	return nil
}

// price is what a unit or a kilo costs today, in a line of this many.
func (p *product) price(quantity Quantity) Money {
	price, reached := p.terms.Price, Quantity(0)
	for from, bulkPrice := range p.bulk {
		if from <= quantity && from > reached {
			price, reached = bulkPrice, from
		}
	}
	return price
}

// total is what there is in all the warehouses together.
func (p *product) total() amount {
	total := amount{present: 0, reserved: 0}
	for _, a := range p.in {
		total = total.plus(a)
	}
	return total
}

func (p *product) receive(quantity Quantity, warehouse string) {
	p.in[warehouse] = p.in[warehouse].plus(amount{present: quantity, reserved: 0})
}

func (p *product) move(quantity Quantity, from, to string) error {
	if quantity > p.in[from].free() {
		return fmt.Errorf("not enough %s in %s", p.sku, from)
	}
	p.receive(-quantity, from)
	p.receive(quantity, to)
	return nil
}

// reserve takes this many, that have to be free, and gives how many are from each warehouse: all from the first that has
// them, or else what each one has, in their order, until there is enough.
func (p *product) reserve(quantity Quantity, warehouses []string) map[string]Quantity {
	taken := map[string]Quantity{}
	for _, w := range warehouses {
		if p.in[w].free() >= quantity {
			taken[w] = quantity
			break
		}
	}
	if len(taken) == 0 {
		for _, w := range warehouses {
			if n := min(quantity, p.in[w].free()); n > 0 {
				taken[w] = n
				quantity -= n
			}
		}
	}
	for w, n := range taken {
		p.in[w] = p.in[w].plus(amount{present: 0, reserved: n})
	}
	return taken
}

// release ends the reservation of this many.
func (p *product) release(quantity Quantity, warehouse string) {
	p.in[warehouse] = p.in[warehouse].plus(amount{present: 0, reserved: -quantity})
}

// send takes out this many that were reserved.
func (p *product) send(quantity Quantity, warehouse string) {
	p.in[warehouse] = p.in[warehouse].plus(amount{present: -quantity, reserved: -quantity})
}

// stock is the line of the product and, if there are several warehouses, one for each that has any of it.
func (p *product) stock(warehouses []string) []string {
	lines := []string{fmt.Sprintf("%s %s", p.sku, p.total().write(p.measure))}
	if len(warehouses) == 1 {
		return lines
	}
	for _, w := range warehouses {
		if p.in[w].present > 0 {
			lines = append(lines, fmt.Sprintf("  %s %s", w, p.in[w].write(p.measure)))
		}
	}
	return lines
}

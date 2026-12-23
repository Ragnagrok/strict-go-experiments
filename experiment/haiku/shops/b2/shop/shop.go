// Package shop reads commands and writes what they answer.
package shop

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

var errBadCommand = errors.New("bad command")

// mainWarehouse is the warehouse there is from the start, and the one that receive takes when none is named.
const mainWarehouse = "MAIN"

// Shop holds the warehouses, the products, the codes for discounts, and the orders of the customers.
// A command that fails changes nothing.
type Shop struct {
	warehouses []string // in the order they were made; MAIN from the start
	products   map[string]product
	codes      map[string]Code
	orders     []order            // order n is orders[n-1]
	customers  map[string]account // by name: every customer has an order
	waits      int                // how many times an order has begun to wait, so far
}

// product is what the shop has of one SKU: its name, price and tax now, whether it is sold by the kilo,
// its bulk prices, and how much is in stock and reserved in each warehouse.
type product struct {
	name     string
	price    int // in cents
	tax      int // a percent
	kg       bool
	bulks    []bulk // from the lowest qty
	stock    map[string]quantity
	reserved map[string]quantity
}

// totals is what the product has in all the warehouses together: in stock, and reserved.
func (p product) totals() (quantity, quantity) {
	inStock, reserved := quantity(0), quantity(0)
	for _, n := range p.stock {
		inStock += n
	}
	for _, n := range p.reserved {
		reserved += n
	}
	return inStock, reserved
}

// free is what the product has in a warehouse that is not reserved.
func (p product) free(wh string) quantity {
	return p.stock[wh] - p.reserved[wh]
}

// New is a shop with no products, no codes and no orders, and the warehouse MAIN.
func New() *Shop {
	return &Shop{warehouses: []string{mainWarehouse}, products: map[string]product{}, codes: map[string]Code{}, orders: nil, customers: map[string]account{}, waits: 0}
}

// Run answers each line of the input, and writes the answers to out.
func Run(in io.Reader, out io.Writer) error {
	s, lines, w := New(), bufio.NewScanner(in), bufio.NewWriter(out)
	lines.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for lines.Scan() {
		answer, err := s.Do(lines.Text())
		if err != nil {
			answer = fmt.Sprintf("error: %v\n", err)
		}
		fmt.Fprint(w, answer)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return lines.Err()
}

// Do answers one line of the input: what the command writes, or the error that it says. A line that
// is nothing writes nothing.
func (s *Shop) Do(text string) (string, error) {
	if isNothing(text) {
		return "", nil
	}
	command, ok := readCommand(text)
	if !ok {
		return "", errBadCommand
	}
	switch c := command.(type) {
	case Product:
		return "", s.setProduct(c)
	case Warehouse:
		return "", s.warehouse(c)
	case Receive:
		if err := s.receive(c); err != nil {
			return "", err
		}
		return s.afterChange(""), nil
	case Move:
		return "", s.move(c)
	case Bulk:
		return "", s.setBulk(c)
	case Code:
		return "", s.setCode(c)
	case Use:
		return "", s.use(c)
	case Stock:
		return s.stock(), nil
	case Open:
		return s.open(c), nil
	case Add:
		return "", s.add(c)
	case Remove:
		return "", s.remove(c)
	case Place:
		return s.place(c)
	case Ship:
		return s.ship(c)
	case ShipFrom:
		return s.shipFrom(c)
	case Cancel:
		if err := s.cancel(c); err != nil {
			return "", err
		}
		return s.afterChange(""), nil
	case Show:
		return s.show(c)
	case Orders:
		return s.listOrders(false, draft), nil
	case OrdersIn:
		return s.listOrders(true, c.State), nil
	case Return:
		said, err := s.returnLine(c)
		if err != nil {
			return "", err
		}
		return s.afterChange(said), nil
	case Pay:
		return "", s.pay(c)
	case Balance:
		return s.balance(c)
	case Customers:
		return s.customerLines(), nil
	case Limit:
		return "", s.limit(c)
	default:
		panic(fmt.Sprintf("no such command: %T", c))
	}
}

// isNothing says a line that has only spaces, or whose first character that is not a space is #.
func isNothing(text string) bool {
	t := strings.TrimLeft(text, " ")
	return t == "" || t[0] == '#'
}

// setProduct makes a new product, or gives the one there is another name, price and tax. Its bulk
// prices, stock and reservations stay. A product stays sold as it was: by the kilo or by the unit.
func (s *Shop) setProduct(c Product) error {
	p := product{name: c.Name, price: c.Price, tax: c.Tax, kg: c.Kg, bulks: nil, stock: map[string]quantity{}, reserved: map[string]quantity{}}
	if old, ok := s.products[c.SKU]; ok {
		if old.kg != c.Kg {
			if old.kg {
				return fmt.Errorf("%s is sold by the kilo", c.SKU)
			}
			return fmt.Errorf("%s is sold by the unit", c.SKU)
		}
		p.bulks, p.stock, p.reserved = old.bulks, old.stock, old.reserved
	}
	s.products[c.SKU] = p
	return nil
}

func (s *Shop) hasWarehouse(name string) bool {
	return slices.Contains(s.warehouses, name)
}

// warehouse makes a new warehouse.
func (s *Shop) warehouse(c Warehouse) error {
	if s.hasWarehouse(c.Name) {
		return fmt.Errorf("warehouse %s exists", c.Name)
	}
	s.warehouses = append(s.warehouses, c.Name)
	return nil
}

// receive puts more of a product in a warehouse.
func (s *Shop) receive(c Receive) error {
	if _, ok := s.products[c.SKU]; !ok {
		return fmt.Errorf("no product %s", c.SKU)
	}
	if !s.hasWarehouse(c.Warehouse) {
		return fmt.Errorf("no warehouse %s", c.Warehouse)
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	s.adjust(c.SKU, c.Warehouse, c.Qty, 0)
	return nil
}

// move takes some of a product that is free in one warehouse, and puts it in another. What is reserved
// stays where it is.
func (s *Shop) move(c Move) error {
	p, ok := s.products[c.SKU]
	if !ok {
		return fmt.Errorf("no product %s", c.SKU)
	}
	if !s.hasWarehouse(c.From) {
		return fmt.Errorf("no warehouse %s", c.From)
	}
	if !s.hasWarehouse(c.To) {
		return fmt.Errorf("no warehouse %s", c.To)
	}
	if err := s.checkUnit(c.SKU, c.Qty); err != nil {
		return err
	}
	if p.free(c.From) < c.Qty {
		return fmt.Errorf("not enough %s in %s", c.SKU, c.From)
	}
	s.adjust(c.SKU, c.From, -c.Qty, 0)
	s.adjust(c.SKU, c.To, c.Qty, 0)
	return nil
}

// checkUnit is the error of a quantity that a product sold by the unit cannot have: one that is not whole.
// The product must exist.
func (s *Shop) checkUnit(sku string, q quantity) error {
	p, ok := s.products[sku]
	if !ok {
		return nil
	}
	if p.kg || q%1000 == 0 {
		return nil
	}
	return fmt.Errorf("%s is sold by the unit", sku)
}

// qtyText writes a quantity of a SKU as the shop does: with " kg" after it for one sold by the kilo.
func (s *Shop) qtyText(sku string, q quantity) string {
	p, ok := s.products[sku]
	if !ok {
		return quantityText(q, false)
	}
	return quantityText(q, p.kg)
}

// adjust changes what a product has in a warehouse, in stock and reserved, by these amounts.
func (s *Shop) adjust(sku, wh string, stock, reserved quantity) {
	p, ok := s.products[sku]
	if !ok {
		return
	}
	p.stock[wh] += stock
	p.reserved[wh] += reserved
}

// stock writes a line for each product, in the order of its SKU, and with more than one warehouse a
// line under it for each warehouse that has some of it.
func (s *Shop) stock() string {
	var b strings.Builder
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		p, ok := s.products[sku]
		if !ok {
			continue
		}
		inStock, reserved := p.totals()
		writeLevel(&b, "", sku, inStock, reserved, p.kg)
		if len(s.warehouses) > 1 {
			for _, wh := range s.warehouses {
				if p.stock[wh] > 0 {
					writeLevel(&b, "  ", wh, p.stock[wh], p.reserved[wh], p.kg)
				}
			}
		}
	}
	return b.String()
}

// writeLevel writes a name with how much is in stock, and how much of that is reserved if any.
func writeLevel(b *strings.Builder, indent, name string, inStock, reserved quantity, kg bool) {
	fmt.Fprintf(b, "%s%s %s", indent, name, quantityText(inStock, kg))
	if reserved > 0 {
		fmt.Fprintf(b, " (%s reserved)", quantityText(reserved, kg))
	}
	b.WriteString("\n")
}

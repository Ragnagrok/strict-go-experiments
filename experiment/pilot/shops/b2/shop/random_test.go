package shop

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// fixedBills are those of the orders that are not drafts, by index.
func fixedBills(s *Shop) map[int]string {
	bills := map[int]string{}
	for i, o := range s.orders {
		if o.state != Draft {
			bills[i] = o.bill().String()
		}
	}
	return bills
}

// checkBill looks at what is so in any bill.
func checkBill(t *testing.T, b bill) {
	t.Helper()
	var costs, taxes, parts Money
	for _, l := range b.lines {
		costs += l.cost
		parts += l.partFor(l.qty)
	}
	for _, x := range b.taxes {
		taxes += x.amount
	}
	if b.taken < 0 || b.taken > costs || b.net != costs-b.taken || b.total != b.net+taxes || b.total != parts || (!b.hasCode && b.taken != 0) {
		t.Fatalf("does not add up:\n%s", b)
	}
}

// quantities are those of a SKU, or of a SKU in a warehouse.
type quantities map[string]Quantity

func (q quantities) add(portions []portion) {
	for _, p := range portions {
		q[p.sku] += p.qty
		q[p.sku+" in "+p.from.name] += p.qty
	}
}

// mustWait looks at that there is not enough for an order that waits, and that the shop knows that it does.
func mustWait(s *Shop, o *order) error {
	if !slices.Contains(s.waiting, o) {
		return fmt.Errorf("order %d is forgotten", o.number)
	}
	for _, l := range o.lines {
		if _, ok := choose(s.warehouses, l.product.item, l.qty); !ok {
			return nil
		}
	}
	return fmt.Errorf("order %d waits for nothing", o.number)
}

// checkStock looks at that what is reserved in each warehouse is what the orders have there, that there is always that much, that
// what arrived or came back is in the shop or left it, and that what an order has is reserved or left.
func checkStock(s *Shop, received quantities) error {
	reserved, sent := quantities{}, quantities{}
	for _, o := range s.orders {
		ofOrder := quantities{}
		ofOrder.add(o.reserved)
		reserved.add(o.reserved)
		for _, p := range o.parcels {
			ofOrder.add(p.portions)
			sent.add(p.portions)
		}
		for sku, qty := range o.returned {
			sent[sku] -= qty
			if qty < 1 || qty > ofOrder[sku] {
				return fmt.Errorf("%s %s came back of order %d", qty, sku, o.number)
			}
		}
		if open := o.state == Placed || o.state == Sending; open != (len(o.reserved) > 0) {
			return fmt.Errorf("order %d is %s and has %d reservations", o.number, o.state, len(o.reserved))
		}
		if left := o.state == Sending || o.state == Shipped; left != (len(o.parcels) > 0) {
			return fmt.Errorf("order %d is %s and has %d parcels", o.number, o.state, len(o.parcels))
		}
		if o.state == Waiting {
			if err := mustWait(s, o); err != nil {
				return err
			}
		}
		if o.state == Draft || o.state == Waiting || o.state == Cancelled {
			continue
		}
		for _, l := range o.bill().lines {
			if l.qty != ofOrder[l.sku] {
				return fmt.Errorf("order %d has %s %s, but %s reserved or sent", o.number, l.qty, l.sku, ofOrder[l.sku])
			}
		}
	}
	for sku := range s.products {
		stock := Quantity(0)
		for _, w := range s.warehouses {
			here := w.shelves[sku]
			stock += here.stock
			if here.free() < 0 || here.reserved != reserved[sku+" in "+w.name] {
				return fmt.Errorf("%s has %s %+v", w.name, sku, here)
			}
		}
		if stock+sent[sku] != received[sku] {
			return fmt.Errorf("there are %s %s", stock, sku)
		}
	}
	return nil
}

// accounts are what each customer paid or was given back, by name.
type accounts map[string]Money

// check looks at that each customer owes the totals of their orders less that.
func (a accounts) check(s *Shop) error {
	owed := map[string]Money{}
	for _, o := range s.orders {
		if o.state != Draft && o.state != Cancelled {
			owed[o.customer.name] += o.bill().total
		}
	}
	for name, c := range s.customers {
		if got, want := c.owes(), owed[name]-a[name]; got != want {
			return fmt.Errorf("%s owes %d, not %d", name, got, want)
		}
	}
	return nil
}

// With random commands, no bill changes once its order is not a draft, but for that of one cancelled while it was sending; the
// stock and the accounts add up, nobody places an order over their limit, and a command that fails changes nothing.
func TestRandomCommands(t *testing.T) {
	// C is sold by the kilo.
	skus, kg, places := []string{"A", "B", "C"}, map[string]string{"C": " kg"}, []string{"MAIN", "S", "N"}
	for range 100 {
		s, received, settled, script := New(), quantities{}, accounts{}, strings.Builder{}
		seen := func() string {
			all := s.listStock() + s.listCustomers()
			for _, o := range s.orders {
				all += o.show()
			}
			return all
		}
		// Without something to sell and to order from the start, few scripts would get as far as a return.
		start := []string{"warehouse S", "order Bo", "order Al", "order Bo"}
		for i, sku := range skus {
			start = append(start, fmt.Sprintf("product %s x 1.%d7 %d%%%s", sku, i, 7*i, kg[sku]), fmt.Sprintf("receive %s 9", sku),
				fmt.Sprintf("receive %s 5 S", sku), fmt.Sprintf("add %d %s %d", 1+i, sku, 5+2*i))
			received[sku] += 14 * one
		}
		for _, command := range start {
			script.WriteString(command + "\n")
			if _, err := s.Do(command); err != nil {
				t.Fatalf("%v after:\n%s", err, script.String())
			}
		}
		for range 200 {
			sku, n, qty, place, name := skus[rand.Intn(3)], 1+rand.Intn(5), 1+rand.Intn(9), places[rand.Intn(3)], []string{"Bo", "Al"}[rand.Intn(2)]
			// Some that are not whole are of what is sold by the unit, and are errors.
			part := []string{"", "", ".0", ".5", ".125", ".07"}[rand.Intn(6)]
			commands := []string{
				fmt.Sprintf("product %s N%d %d.50%s", sku, qty, qty, kg[sku]), fmt.Sprintf("receive %s %d%s %s", sku, qty, part, place), "order " + name,
				fmt.Sprintf("add %d %s %d%s", n, sku, qty, part), fmt.Sprintf("add %d %s %d", n, sku, qty), fmt.Sprintf("remove %d %s", n, sku),
				fmt.Sprintf("product %s T%d %d.05 %d%%%s", sku, qty, qty, 7*n, kg[sku]), fmt.Sprintf("bulk %s %d%s 0.%d9", sku, qty, part, n),
				fmt.Sprintf("code C%d %d%% %s", n%2, 11*qty, sku), fmt.Sprintf("code C%d %d.99", n%2, qty), "code C0 5% A X",
				fmt.Sprintf("use %d C%d", n, qty%3), fmt.Sprintf("use %d none", n), "warehouse " + place,
				fmt.Sprintf("move %s %d%s %s %s", sku, qty, part, place, places[n%3]), fmt.Sprintf("ship %d %s", n, place),
				fmt.Sprintf("place %d", n), fmt.Sprintf("place %d", n), fmt.Sprintf("ship %d", n), fmt.Sprintf("cancel %d", n),
				fmt.Sprintf("return %d %s %d%s", n, sku, qty/3, part), fmt.Sprintf("return %d %s 1 %s", n, sku, place),
				fmt.Sprintf("pay %s %d.25", name, qty), fmt.Sprintf("limit %s %d.00", name, 5*qty), fmt.Sprintf("limit %s none", name),
			}
			i := rand.Intn(len(commands))
			script.WriteString(commands[i] + "\n")
			before, fixed := seen(), fixedBills(s)
			if commands[i] == fmt.Sprintf("cancel %d", n) && n <= len(s.orders) && s.orders[n-1].state == Sending {
				delete(fixed, n-1)
			}
			answer, err := s.Do(commands[i])
			if err != nil && seen() != before {
				t.Fatalf("%v, but it changed:\n%s", err, script.String())
			}
			for n, b := range fixed {
				if now := s.orders[n].bill().String(); now != b {
					t.Fatalf("order %d was:\n%s\nand is:\n%s\nafter:\n%s", n+1, b, now, script.String())
				}
			}
			for _, o := range s.orders {
				checkBill(t, o.bill())
			}
			if err == nil && i == 1 {
				arrived, _ := readQuantity(fmt.Sprintf("%d%s", qty, part))
				received[sku] += arrived
			}
			var units, cents Money
			if _, scanErr := fmt.Sscanf(answer, "refund %d.%d", &units, &cents); scanErr == nil {
				settled[s.orders[n-1].customer.name] += 100*units + cents
			}
			if err == nil && strings.HasPrefix(commands[i], "pay ") {
				settled[name] += Money(100*qty + 25)
			}
			if err := settled.check(s); err != nil {
				t.Fatalf("%v after:\n%s", err, script.String())
			}
			if err == nil && strings.HasPrefix(commands[i], "place ") {
				c := s.orders[n-1].customer
				if l, ok := c.limit.(LimitOf); ok && c.owes() > l.Amount {
					t.Fatalf("%s is over the limit after:\n%s", c.name, script.String())
				}
			}
			if err := checkStock(s, received); err != nil {
				t.Fatalf("%v after:\n%s", err, script.String())
			}
		}
	}
}

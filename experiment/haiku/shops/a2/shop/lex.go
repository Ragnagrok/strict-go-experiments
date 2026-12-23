package shop

import (
	"regexp"
	"strconv"
	"strings"
)

// A word is one of the words of a line. A quoted word is a NAME or a CUSTOMER between double quotes: it may have
// spaces, and it never has the quotes.
type word struct {
	text   string
	quoted bool
}

// words splits a line into its words, separated by spaces. ok is false when a quote is anywhere but around a whole word,
// or when a quoted text is empty or does not end.
func words(line string) (ws []word, ok bool) {
	rest := line
	for {
		rest = strings.TrimLeft(rest, " ")
		if rest == "" {
			return ws, true
		}
		if rest[0] == '"' {
			end := strings.IndexByte(rest[1:], '"')
			if end < 0 {
				return nil, false
			}
			text := rest[1 : 1+end]
			rest = rest[2+end:]
			if text == "" || (rest != "" && rest[0] != ' ') {
				return nil, false
			}
			ws = append(ws, word{text: text, quoted: true})
			continue
		}
		end := strings.IndexByte(rest, ' ')
		if end < 0 {
			end = len(rest)
		}
		text := rest[:end]
		if strings.Contains(text, `"`) {
			return nil, false
		}
		ws = append(ws, word{text: text})
		rest = rest[end:]
	}
}

var (
	skuForm      = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)
	numberForm   = regexp.MustCompile(`^[1-9][0-9]{0,5}$`)
	qtyForm      = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,3})?$`)
	amountForm   = regexp.MustCompile(`^(0|[1-9][0-9]{0,6})\.[0-9]{2}$`)
	taxForm      = regexp.MustCompile(`^(0|[1-9][0-9]?|100)%$`)
	discountForm = regexp.MustCompile(`^([1-9][0-9]?|100)%$`)
)

// sku is a SKU: a plain word of its form.
func sku(w word) (string, bool) {
	return w.text, !w.quoted && skuForm.MatchString(w.text)
}

// number is an ORDER or a QTY: a plain whole number of one to six digits, not starting with 0.
func number(w word) (int, bool) {
	if w.quoted || !numberForm.MatchString(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(w.text)
	return n, err == nil
}

// amount is money: a plain AMOUNT, as cents.
func amount(w word) (int, bool) {
	if w.quoted || !amountForm.MatchString(w.text) {
		return 0, false
	}
	whole, cents, _ := strings.Cut(w.text, ".")
	a, err1 := strconv.Atoi(whole)
	b, err2 := strconv.Atoi(cents)
	return a*100 + b, err1 == nil && err2 == nil
}

// taxPercent is a TAX: a plain percent from 0% to 100%, with no 0 at the start but for 0%.
func taxPercent(w word) (int, bool) {
	return percentOf(w, taxForm)
}

// discountOf is a DISCOUNT: a plain percent from 1% to 100%, or else a plain AMOUNT above 0.00. Exactly one of percent
// and amount is above 0 when ok.
func discountOf(w word) (percent, cents int, ok bool) {
	if p, ok := percentOf(w, discountForm); ok {
		return p, 0, true
	}
	if a, ok := amount(w); ok && a > 0 {
		return 0, a, true
	}
	return 0, 0, false
}

// percentOf reads a percent of the form, such as 10%.
func percentOf(w word, form *regexp.Regexp) (int, bool) {
	if w.quoted || !form.MatchString(w.text) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSuffix(w.text, "%"))
	return n, err == nil
}

// quantity is a QTY: a whole number of one to six digits, or one with a point and one to three digits after it; it is
// above 0. It is read in thousandths: 2.5 is 2500, 3 is 3000.
func quantity(w word) (int, bool) {
	if w.quoted || !qtyForm.MatchString(w.text) {
		return 0, false
	}
	whole, frac, _ := strings.Cut(w.text, ".")
	n, err1 := strconv.Atoi(whole)
	f, err2 := strconv.Atoi(frac + strings.Repeat("0", 3-len(frac)))
	q := n*1000 + f
	return q, err1 == nil && err2 == nil && q > 0
}

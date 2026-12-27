package making

import (
	"regexp"
	"strconv"
	"strings"
)

// A paper prints a value with more than its digits: what it may be out by after ± and
// letters that say which values do not differ.
var (
	digits = regexp.MustCompile(`^[0-9.]+(?: × 10\^[0-9]+)?`)
	give   = regexp.MustCompile(`± *([0-9.]+)`)
)

// raised are the figures of a power of ten as they are written.
var raised = strings.NewReplacer("0", "⁰", "1", "¹", "2", "²", "3", "³", "4", "⁴", "5", "⁵", "6", "⁶", "7", "⁷", "8", "⁸", "9", "⁹")

// Digits are the value's own as its paper prints them, with nothing else of what is printed.
func (p Point) Digits() string {
	number, power, has := strings.Cut(digits.FindString(p.Printed), "^")
	if has {
		number += raised.Replace(power)
	}
	return number
}

// Give is what the paper says after ±, as it prints it and as a number; false where it says
// nothing.
func (p Point) Give() (printed string, by float64, ok bool) {
	found := give.FindStringSubmatch(p.Printed)
	if found == nil {
		return "", 0, false
	}
	by, err := strconv.ParseFloat(found[1], 64)
	return found[1], by, err == nil
}

// Between is what a mean's own values lie between; false where the paper does not say.
func (p Point) Between() (low, high float64, ok bool) {
	low, none := strconv.ParseFloat(p.Least, 64)
	high, neither := strconv.ParseFloat(p.Most, 64)
	return low, high, none == nil && neither == nil
}

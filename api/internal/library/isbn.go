package library

import (
	"fmt"
	"strings"
	"unicode"
)

// NormalizeISBN strips spaces and hyphens and returns the ISBN when its check
// digit is right, or "" when it isn't an ISBN.
func NormalizeISBN(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		switch {
		case r >= '0' && r <= '9' || r == 'X':
			b.WriteRune(r)
		case r == '-' || r == '\u2010' || r == '\u2011' || r == '\u2013' || unicode.IsSpace(r):
		default:
			return ""
		}
	}
	n := b.String()
	switch len(n) {
	case 10:
		sum := 0
		for i, c := range n {
			d := int(c - '0')
			if c == 'X' {
				if i != 9 {
					return ""
				}
				d = 10
			}
			sum += (10 - i) * d
		}
		if sum%11 == 0 {
			return n
		}
	case 13:
		if !strings.Contains(n, "X") && check13(n[:12]) == n[12:] {
			return n
		}
	}
	return ""
}

// ISBN10To13 converts a valid 10-digit ISBN to its 13-digit form.
func ISBN10To13(isbn10 string) string {
	body := "978" + isbn10[:9]
	return body + check13(body)
}

func check13(first12 string) string {
	sum := 0
	for i, c := range first12 {
		d := int(c - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return fmt.Sprint((10 - sum%10) % 10)
}

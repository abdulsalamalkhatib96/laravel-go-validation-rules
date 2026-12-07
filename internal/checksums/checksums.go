package checksums

// Mod97 checks ISO 7064 alphanumeric identifiers without large integers.
func Mod97(s string) bool {
	r := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			r = (r*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			r = (r*100 + int(c-'A') + 10) % 97
		default:
			return false
		}
	}
	return r == 1
}
func Luhn(s string) bool {
	sum := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		d := int(s[i] - '0')
		if (len(s)-1-i)%2 == 1 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return len(s) > 0 && sum%10 == 0
}
func GTIN(s string) bool {
	sum := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		d := int(s[i] - '0')
		if (len(s)-1-i)%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return len(s) > 0 && sum%10 == 0
}
func Mod11(s string, isbn bool) bool {
	sum := 0
	n := 8
	if isbn {
		n = 10
	}
	if len(s) != n {
		return false
	}
	for i := range len(s) {
		d := int(s[i] - '0')
		if i == n-1 && s[i] == 'X' {
			d = 10
		} else if s[i] < '0' || s[i] > '9' {
			return false
		}
		sum += (n - i) * d
	}
	return sum%11 == 0
}

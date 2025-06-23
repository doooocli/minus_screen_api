package imsi

import "strconv"

func CalcLuhnCheckDigit(s string) string {
	sum := 0
	alt := false
	for i := len(s) - 1; i >= 0; i-- {
		n, _ := strconv.Atoi(s[i : i+1])
		if alt {
			n *= 2
			if n > 9 {
				n = (n % 10) + 1
			}
		}
		sum += n
		alt = !alt
	}
	return strconv.Itoa((10 - (sum % 10)) % 10)
}

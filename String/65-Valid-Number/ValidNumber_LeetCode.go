
func isNumber(s string) bool {
	num := false
	exp := false
	dot := false

	for i := 0; i < len(s); i++ {
		c := s[i]

		if c >= '0' && c <= '9' {
			num = true
		} else if c == '+' || c == '-' {
			if i != 0 && s[i-1] != 'e' && s[i-1] != 'E' {
				return false
			}
			num = false
		} else if c == '.' {
			if dot || exp {
				return false
			}
			dot = true
		} else if c == 'e' || c == 'E' {
			if exp || !num {
				return false
			}
			exp = true
			num = false
		} else {
			return false
		}
	}

	return num
}

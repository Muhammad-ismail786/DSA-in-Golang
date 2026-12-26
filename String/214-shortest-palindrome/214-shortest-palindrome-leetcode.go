
func shortestPalindrome(s string) string {
	rev := []byte(s)

	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}

	combined := s + "#" + string(rev)

	lps := make([]int, len(combined))

	length := 0

	for i := 1; i < len(combined); {
		if combined[i] == combined[length] {
			length++
			lps[i] = length
			i++
		} else {
			if length != 0 {
				length = lps[length-1]
			} else {
				lps[i] = 0
				i++
			}
		}
	}

	longestPalindrome := lps[len(lps)-1]

	remaining := []byte(s[longestPalindrome:])

	for i, j := 0, len(remaining)-1; i < j; i, j = i+1, j-1 {
		remaining[i], remaining[j] = remaining[j], remaining[i]
	}

	return string(remaining) + s
}

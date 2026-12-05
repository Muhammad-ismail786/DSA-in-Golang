package main

import "fmt"

func fullJustify(words []string, maxWidth int) []string {
	result := []string{}
	n := len(words)
	i := 0

	for i < n {
		j := i
		totalChars := 0

		// Pack as many words as possible
		for j < n && totalChars+len(words[j])+(j-i) <= maxWidth {
			totalChars += len(words[j])
			j++
		}

		wordCount := j - i
		spaces := maxWidth - totalChars
		line := make([]byte, 0, maxWidth)

		// Last line or single word: left justified
		if j == n || wordCount == 1 {
			for k := i; k < j; k++ {
				line = append(line, words[k]...)

				if k < j-1 {
					line = append(line, ' ')
				}
			}

			for len(line) < maxWidth {
				line = append(line, ' ')
			}
		} else {
			gaps := wordCount - 1
			spacesPerGap := spaces / gaps
			extraSpaces := spaces % gaps

			for k := i; k < j-1; k++ {
				line = append(line, words[k]...)

				currentSpaces := spacesPerGap

				if k-i < extraSpaces {
					currentSpaces++
				}

				for s := 0; s < currentSpaces; s++ {
					line = append(line, ' ')
				}
			}

			line = append(line, words[j-1]...)
		}

		result = append(result, string(line))
		i = j
	}

	return result
}

func main() {
	words := []string{
		"This", "is", "an", "example",
		"of", "text", "justification.",
	}

	maxWidth := 16

	result := fullJustify(words, maxWidth)

	for _, line := range result {
		fmt.Printf("|%s|\n", line)
	}
}

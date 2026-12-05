# LeetCode 68. Text Justification

## Intuition

My first thought is to place as many words as possible in each line without exceeding `maxWidth`.

After selecting the words for a line, I need to distribute spaces between them so that every line has exactly `maxWidth` characters.

There are two special cases:
- The last line should be left-justified.
- A line containing only one word should also be left-justified.

## Approach

1. Use two pointers, `i` and `j`, to find how many words can fit in the current line.
2. Calculate the total number of characters in those words.
3. Calculate the remaining spaces using `maxWidth - totalChars`.
4. If it is the last line or there is only one word:
   - Put one space between consecutive words.
   - Add the remaining spaces at the end.
5. Otherwise:
   - Calculate the number of gaps between words.
   - Divide the available spaces equally among the gaps.
   - Distribute any extra spaces from left to right.
6. Add the completed line to the result.
7. Repeat until all words have been processed.

## Complexity

- **Time complexity:** \(O(n \times maxWidth)\), where `n` is the number of words.

- **Space complexity:** \(O(n \times maxWidth)\) for the output.

## Code

```go
func fullJustify(words []string, maxWidth int) []string {
    result := []string{}
    n := len(words)
    i := 0

    for i < n {
        j := i
        totalChars := 0

        for j < n && totalChars+len(words[j])+(j-i) <= maxWidth {
            totalChars += len(words[j])
            j++
        }

        wordCount := j - i
        spaces := maxWidth - totalChars
        line := make([]byte, 0, maxWidth)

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
```

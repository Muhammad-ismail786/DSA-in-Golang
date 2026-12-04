# 65. Valid Number

## Intuition

My first thought is to traverse the string character by character and validate each character according to the rules of a valid number.

We use three boolean variables:

- `num`: Checks whether a digit has been found.
- `exp`: Checks whether an exponent (`e` or `E`) has appeared.
- `dot`: Checks whether a decimal point has appeared.

## Approach

1. Traverse the string from left to right.
2. If the character is a digit, set `num = true`.
3. Allow `+` or `-` only at the beginning or immediately after `e/E`.
4. Allow a decimal point only once and before the exponent.
5. Allow `e/E` only once and only after a digit.
6. Return `false` if any invalid character or condition is found.
7. Finally, return `num` to ensure the number ends with a digit.

## Complexity

- Time complexity: \(O(n)\)
- Space complexity: \(O(1)\)

## Code

```go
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
```

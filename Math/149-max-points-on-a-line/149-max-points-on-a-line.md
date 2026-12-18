
# 149. Max Points on a Line

## Intuition

We need to find the maximum number of points that lie on the same straight line.

We can use the slope between two points to determine whether they lie on the same line. If multiple points have the same slope from a fixed starting point, they belong to the same straight line.

We use GCD (Greatest Common Divisor) to simplify the slope so equivalent slopes have the same representation.

## Approach

1. Iterate through each point and consider it as the starting point.
2. Calculate `dx` and `dy` between the starting point and every other point.
3. Use GCD to simplify the slope.
4. Normalize the slope to handle negative, horizontal, and vertical lines.
5. Use a struct as a key in a Go map to store normalized slopes.
6. Count the frequency of each slope.
7. Update the maximum number of points found on the same line.

Finally, return the maximum count.

## Complexity

- Time complexity: O(n² log C)

  We iterate through every pair of points and use GCD to normalize their slopes, where C represents the maximum coordinate difference.

- Space complexity: O(n)

  The hash map stores at most n-1 different slopes for each starting point.

## Code

```go
func maxPoints(points [][]int) int {

    gcd := func(a, b int) int {
        for b != 0 {
            a, b = b, a%b
        }
        return a
    }

    abs := func(x int) int {
        if x < 0 {
            return -x
        }
        return x
    }

    n := len(points)

    if n <= 2 {
        return n
    }

    ans := 0

    type Slope struct {
        dy int
        dx int
    }

    for i := 0; i < n; i++ {
        slopeCount := make(map[Slope]int)
        currentMax := 0

        for j := i + 1; j < n; j++ {
            dx := points[j][0] - points[i][0]
            dy := points[j][1] - points[i][1]

            g := gcd(abs(dx), abs(dy))

            dx /= g
            dy /= g

            if dx < 0 {
                dx = -dx
                dy = -dy
            }

            if dx == 0 {
                dy = 1
            }

            if dy == 0 {
                dx = 1
            }

            slope := Slope{
                dy: dy,
                dx: dx,
            }

            slopeCount[slope]++

            if slopeCount[slope] > currentMax {
                currentMax = slopeCount[slope]
            }
        }

        if currentMax+1 > ans {
            ans = currentMax + 1
        }
    }

    return ans
}
```

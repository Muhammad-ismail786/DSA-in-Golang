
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

			// Normalize slope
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

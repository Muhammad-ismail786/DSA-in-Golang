
func getPermutation(n int, k int) string {

	nums := make([]int, 0, n)
	fact := 1

	// Step 1: Create numbers and calculate factorial
	for i := 1; i < n; i++ {
		fact *= i
		nums = append(nums, i)
	}

	nums = append(nums, n)

	// Step 2: Convert k into zero-based indexing
	k--

	ans := ""

	// Step 3: Find each digit
	for len(nums) > 0 {

		index := k / fact

		ans += strconv.Itoa(nums[index])

		nums = append(nums[:index], nums[index+1:]...)

		if len(nums) == 0 {
			break
		}

		k %= fact

		fact /= len(nums)
	}

	return ans
}

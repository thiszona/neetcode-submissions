func hasDuplicate(nums []int) bool {
	for i, val := range nums {
		for x := i + 1; x < len(nums); x ++ {
			if val == nums[x] {
				return true
			}
		}
	}
    return false
}

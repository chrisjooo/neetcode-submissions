func findMin(nums []int) int {
	left, right := 0, len(nums)-1
	minRight := nums[len(nums)-1]

	for left <= right {
		mid := (left+right)/2

		if nums[mid] < minRight {
			right = mid-1
			minRight = nums[mid]
		}else {
			left = mid+1
		}

	}
	return minRight
}

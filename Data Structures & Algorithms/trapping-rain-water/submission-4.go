func trap(height []int) int {
    left, right := 0, len(height)-1
	leftMax, rightMax := height[left], height[right]
	result := 0
	for left < right {
		if leftMax < rightMax {
			left++
			leftMax = max(leftMax, height[left])
			result += leftMax - height[left]
		}else {
			right--
			rightMax = max(rightMax, height[right])
			result += rightMax - height[right]
		}
	}
	return result
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}
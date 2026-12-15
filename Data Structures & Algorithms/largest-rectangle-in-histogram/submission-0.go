func largestRectangleArea(heights []int) int {
	stack := []int{}
	n := len(heights)
	leftMost := make([]int, n)
	rightMost := make([]int, n)
	for i := 0; i < n; i++ {
		leftMost[i] = 0
		rightMost[n-1-i] = n-1
	}

	for i := 0; i < n; i++ {
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= heights[i] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			// next element after the smallest (the wall)
			leftMost[i] = stack[len(stack)-1] + 1
		}
		stack = append(stack, i)
	}
	stack = stack[:0]

	for i := n-1; i >= 0; i-- {
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= heights[i] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			rightMost[i] = stack[len(stack)-1] - 1
		}
		stack = append(stack, i)
	}

	maxArea := 0
	for i := 0; i < n; i++ {
		area := heights[i] * (rightMost[i]-leftMost[i]+1)
		maxArea = max(area, maxArea)
	}
	return maxArea
}

func max(a,b int) int {
	if a > b {
		return a
	}
	return b
}
func maxArea(heights []int) int {
	i,j := 0, len(heights)-1
	currMax := -1
	for i < j{
		area := findArea(i,j,heights)
		if area > currMax {
			currMax = area
		}

		if heights[i] <= heights[j]{
			i++
		}else {
			j--
		}
	}
	return currMax
}

func findArea(i,j int, heights []int) int {
	return min(heights[i], heights[j]) * (j-i)
}

func min(i,j int) int {
	if i < j {
		return i
	}
	return j
}
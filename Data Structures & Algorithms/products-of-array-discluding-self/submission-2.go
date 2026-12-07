func productExceptSelf(nums []int) []int {
	prodFront, prodBack := nums[0], nums[len(nums)-1]
	front := []int{prodFront}
	back := []int{prodBack}
	for i := 1; i < len(nums); i++ {
		j := len(nums)-1-i
		prodFront *= nums[i]
		prodBack *= nums[j]
		front = append(front, prodFront)
		back = append(back, prodBack)
	}
	for i, j := 0, len(back)-1; i < j; i, j = i+1, j-1 {
		back[i], back[j] = back[j], back[i]
	}
	ans := []int{}
	for i := 0; i < len(nums); i++ {
		if i == 0{
			ans = append(ans, back[i+1])
		}else if i == len(nums)-1{
			ans = append(ans, front[i-1])
		}else {
			ans = append(ans, front[i-1]*back[i+1])
		}
	}
	return ans
}

// depan    = 1  2  8  48
// belakang = 48 48 24 6

// 48 24 12 8

// product[0] = 48
// product[2] = 24
// product[3] = 12
// product[4] = 8
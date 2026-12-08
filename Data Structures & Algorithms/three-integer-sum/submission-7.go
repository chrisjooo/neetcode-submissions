func threeSum(nums []int) [][]int {
	mapAns := make(map[string]bool)
	sort.Ints(nums)
	for i:= 0; i < len(nums)-2;i++{
		if nums[i] > 0 {
			break
		}
		if i > 0 && nums[i] == nums[i-1]{
			continue
		}
		front := i+1
		for front < len(nums)-1 {
			if front > i+1 && nums[front-1] == nums[front]{
				front++
				continue
			}
			back := len(nums)-1
			for back > front && nums[i]+nums[front]+nums[back] >= 0 {
				if back < len(nums)-1 && nums[back] == nums[back+1]{
					back--
					continue
				}
				curr := nums[i]+nums[front]+nums[back]
				if curr == 0{
					mapAns[encodeKey(nums[i],nums[front],nums[back])] = true
					back = -1
				}else if curr < 0 {
					back = -1 // break
				}else {
					back--
				}
			}
			front++
		}
	}

	ans := [][]int{}
	for k, _ := range mapAns{
		ans = append(ans, decodeKey(k))
	}
	return ans
}

func encodeKey(i,j,k int) string {
	return fmt.Sprintf("%d,%d,%d", i, j ,k)
}

func decodeKey(val string) []int {
	nums := strings.Split(val, ",")
	ans := []int{}
	for _, v := range nums{
		temp, _ := strconv.Atoi(v)
		ans = append(ans, temp)
	}
	return ans
}

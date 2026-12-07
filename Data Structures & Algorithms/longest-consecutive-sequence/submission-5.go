func longestConsecutive(nums []int) int {
	if len(nums) == 0{
		return 0
	}
	
	sort.Ints(nums)

	max := 1
	counter := 1
	temp := nums[0]
	for _, v := range nums{
		if temp != v && v == temp+1{
			counter++
			if counter > max {
				max = counter
			}
		}else if temp == v {
			continue
		}else{
			counter = 1
		}
		temp = v
	}
	return max
}

func twoSum(numbers []int, target int) []int {
	front := 0
	back := len(numbers)-1
	for front < back{
		if numbers[front]+numbers[back] > target {
			back--
		}else if numbers[front]+numbers[back] < target {
			front++
		}else{
			return []int{front+1,back+1}
		}
	}
	return []int{}
}

func twoSum(nums []int, target int) []int {
    mapInt := make(map[int]int)

	for i, v := range nums {
		if _, ok := mapInt[v]; ok{
			return []int{mapInt[v], i}
		}
		mapInt[target-v] = i
	}
	return []int{}
}

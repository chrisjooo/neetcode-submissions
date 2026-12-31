func findDuplicate(nums []int) int {
    mapNumber := make(map[int]int)

	for _,v := range nums{
		if _, ok := mapNumber[v]; !ok {
			mapNumber[v] += 1
		}else {
			return v
		}
	}
	return -1
}

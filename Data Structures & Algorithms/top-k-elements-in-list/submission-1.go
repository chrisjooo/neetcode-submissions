type Frequent struct {
	num int
	val int
}

func topKFrequent(nums []int, k int) []int {
	mapInt := make(map[int]int)
	for _, v := range nums {
		mapInt[v]++
	}

	list := []Frequent{}
	for k,v := range mapInt{
		list = append(list, Frequent{k,v})
	}

	list = mergeSort(list)
	ans := []int{}
	for i := 0; i < k; i++ {
		ans = append(ans, list[i].num)
	}
	return ans
}

func mergeSort(list []Frequent) []Frequent{
	if len(list) == 1 {
		return list
	}

	left := mergeSort(list[0:len(list)/2])
	right := mergeSort(list[len(list)/2:])
	sorted := []Frequent{}
	idxLeft,idxRight := 0,0
	for idxLeft < len(left) && idxRight < len(right) {
		if left[idxLeft].val > right[idxRight].val{
			sorted = append(sorted, left[idxLeft])
			idxLeft++
		}else {
			sorted = append(sorted, right[idxRight])
			idxRight++
		}
	}

	if idxLeft < len(left){
		sorted = append(sorted, left[idxLeft:]...)
	}
	if idxRight < len(right){
		sorted = append(sorted, right[idxRight:]...)
	}
	return sorted
}

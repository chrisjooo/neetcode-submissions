func minEatingSpeed(piles []int, h int) int {
	sort.Ints(piles)
	left,right := 1, piles[len(piles)-1]

	min := -1
	minIdx := -1
	fmt.Println(piles)

	for left <= right{
		mid := (left+right)/2
		val := countHours(piles, mid)
		if val == h {
			if min <= val {
				min = val
				minIdx = mid
			}
			right = mid-1
		}else if val > h{
			left = mid+1
		}else{
			right = mid-1
			if min <= val {
				min = val
				minIdx = mid
			}
		}
	}
	return minIdx
}

func countHours(piles []int, target int) int{
	sum := 0
	for _, v := range piles{
		sum += v/target
		if v%target != 0{
			sum++
		}
	}
	return sum
}
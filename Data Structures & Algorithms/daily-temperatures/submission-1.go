type temps struct {
	val int
	idx int
}

func dailyTemperatures(temperatures []int) []int {
	stack := []temps{}
	ans := make([]int, len(temperatures))

	for k, v := range temperatures {
		if len(stack) > 0 {
			for len(stack) > 0 && stack[len(stack)-1].val < v {
				val := stack[len(stack)-1]
				stack = stack[0:len(stack)-1]

				ans[val.idx] = k-val.idx
			}
		}
		stack = append(stack, temps{v,k})
	}
	for _, v := range stack {
		ans[v.idx] = 0
	}
	return ans
}

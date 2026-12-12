func evalRPN(tokens []string) int {
	stack := []string{}
	for _, v := range tokens {
		switch v{
		case "+", "-", "*", "/":
			curr := 0
			top, _ := strconv.Atoi(stack[len(stack)-1])
			top2, _ := strconv.Atoi(stack[len(stack)-2])
			stack = stack[0:len(stack)-2]
			if v == "+"{
				curr += top + top2
			}
			if v == "-"{
				curr += top2 - top
			}
			if v == "*"{
				curr += top * top2
			}
			if v == "/"{
				curr += top2 / top
			}
			stack = append(stack, strconv.Itoa(curr))
		default:
			stack = append(stack, v)
		}
	}
	ans, _ := strconv.Atoi(stack[0])
	return ans
}

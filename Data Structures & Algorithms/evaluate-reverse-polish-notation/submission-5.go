func evalRPN(tokens []string) int {
	if len(tokens) == 1 {
		val, _ := strconv.Atoi(tokens[0])
		return val
	}
	tempArr := []int{}
	for _, token := range tokens {
		if val, err := strconv.Atoi(token); err == nil {
			tempArr = append(tempArr, val)
		}else {
			switch token{
				case "+":
					val := tempArr[len(tempArr)-2] + tempArr[len(tempArr)-1]
					tempArr = append(tempArr[:len(tempArr)-2], val)
				case "-":
					val := tempArr[len(tempArr)-2] - tempArr[len(tempArr)-1]
					tempArr = append(tempArr[:len(tempArr)-2], val)
				case "*":
					val := tempArr[len(tempArr)-2] * tempArr[len(tempArr)-1]
					tempArr = append(tempArr[:len(tempArr)-2], val)
				case "/":
					val := tempArr[len(tempArr)-2] / tempArr[len(tempArr)-1]
					tempArr = append(tempArr[:len(tempArr)-2], val)
			}
		}
	}
	return tempArr[0]
}

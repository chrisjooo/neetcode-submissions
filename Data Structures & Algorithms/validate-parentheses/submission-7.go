func isValid(s string) bool {
    stack := []byte{}
	for _, v := range s {
		if byte(v) == '(' || byte(v) == '{' || byte(v) == '['{
			stack = append(stack, byte(v))
		}else {
			if len(stack) == 0{
				return false
			}
			switch byte(v){
			case ')':
				if stack[len(stack)-1] != '('{
					return false
				}
			case '}':
				if stack[len(stack)-1] != '{'{
					return false
				}
			case ']':
				if stack[len(stack)-1] != '['{
					return false
				}
			}
			stack = stack[0:len(stack)-1]
		}
	}
	if len(stack) != 0 {
		return false
	}
	return true
}

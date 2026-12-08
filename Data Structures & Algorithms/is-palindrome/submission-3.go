func isPalindrome(s string) bool {
	s = strings.ToLower(s)
	front, back := 0, len(s)-1
	for front < back {
		if validChar(s[front]) && validChar(s[back]){
			if s[front] != s[back]{
				return false
			}
			front++
			back--
		}else{
			if !validChar(s[front]){
				front++
			}
			if !validChar(s[back]){
				back--
			}
		}
	}
	return true
}


func validChar(val byte) bool {
	if val >= 'A' && val <= 'Z' || val >= 'a' && val <= 'z' || val >= '0' && val <= '9'{
		return true
	}
	return false
}
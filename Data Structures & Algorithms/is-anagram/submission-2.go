func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	mapByte := make(map[byte]int)
	for i, v := range s {
		mapByte[byte(v)] += 1
		mapByte[t[i]] -= 1
	}

	for _,v := range mapByte {
		if v != 0 {
			return false
		}
	}
	return true
}

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	ans := ""
	for _, v := range strs{
		ans += fmt.Sprintf("{%v}%s", len(v), v)
	}
	return ans
}

func (s *Solution) Decode(encoded string) []string {
	ans := []string{}
	idx := 0
	for idx < len(encoded) {
		if string(encoded[idx]) == "{"{
			idx++
			length := ""
			for string(encoded[idx]) != "}"{
				length += string(encoded[idx])
				idx++
			}
			idx++
			lengthInt, err := strconv.Atoi(length)
			if err != nil {
				panic(err)
			}
			temp := ""
			for lengthInt > 0{
				temp += string(encoded[idx])
				lengthInt--
				idx++
			}
			ans = append(ans, temp)
		}
	}
	return ans
}

// {5}Hello{5}World



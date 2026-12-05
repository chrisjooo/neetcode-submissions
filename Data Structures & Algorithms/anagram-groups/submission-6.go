func groupAnagrams(strs []string) [][]string {
	mapGroup := make(map[[26]int][]string)

	for _, s := range strs {
		temp := [26]int{}
		for _, v := range s {
			temp[v-'a']++
		}
		mapGroup[temp] = append(mapGroup[temp], s)
	}

	result := [][]string{}
	for _, v := range mapGroup{
		result = append(result, v)
	}
	return result
}

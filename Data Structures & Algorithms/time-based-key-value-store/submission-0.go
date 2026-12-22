type TimeMap struct {
	name map[string][]NameMap
}

type NameMap struct {
	timestamp int
	mood string
}

func Constructor() TimeMap {
	return TimeMap{
		name: make(map[string][]NameMap),
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	if _, ok := this.name[key]; !ok {
		this.name[key] = []NameMap{{timestamp,value}}
	}else {
		this.name[key] = append(this.name[key], NameMap{timestamp,value})
	}
}

func (this *TimeMap) Get(key string, timestamp int) string {
	arrMood := this.name[key]
	
	if len(arrMood) == 0 || arrMood[0].timestamp > timestamp {
		return ""
	}

	if timestamp > arrMood[len(arrMood)-1].timestamp {
		// freebies
		return arrMood[len(arrMood)-1].mood
	}
	
	left,right := 0, len(arrMood)-1
	min := len(arrMood)-1

	for left <= right{
		mid := (left+right) / 2

		if arrMood[mid].timestamp == timestamp {
			return arrMood[mid].mood
		}else if arrMood[mid].timestamp > timestamp {
			right = mid - 1
			min = mid
		}else {
			left = mid + 1
		}	
	}

	return arrMood[min-1].mood
}

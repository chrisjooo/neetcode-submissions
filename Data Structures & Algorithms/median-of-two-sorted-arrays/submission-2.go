func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	totalLen := len(nums1) + len(nums2)
	
	idx, i, j := 0,0,0
	prev := -1
	for idx < totalLen && i < len(nums1) && j < len(nums2) {
		var isI bool
		if nums1[i] < nums2[j] {
			i++
			isI = true
		}else {
			j++
		}

		if totalLen % 2 == 1 {
			if idx == totalLen/2{
				if isI {
					return float64(nums1[i-1])
				}else {
					return float64(nums2[j-1])
				}
			}
		}else {
			if idx == totalLen/2{
				if isI {
					return (float64(nums1[i-1])+float64(prev))/2
				}else {
					return (float64(nums2[j-1])+float64(prev))/2
				}
			}
		}
		idx++
		if isI {
			prev = nums1[i-1]
		}else {
			prev = nums2[j-1]
		}
	}

	for i < len(nums1) {
		if totalLen%2 == 1 {
			if totalLen / 2 == idx {
				return float64(nums1[i])
			}
		}else {
			if totalLen/2 == idx {
				return (float64(nums1[i])+float64(prev))/2
			}
		}
		prev = nums1[i]
		i++
		idx++
	}

	for j < len(nums2) {
		if totalLen%2 == 1 {
			if totalLen / 2 == idx {
				return float64(nums2[j])
			}
		}else {
			if totalLen/2 == idx {
				return (float64(nums2[j])+float64(prev))/2
			}
		}
		prev = nums2[j]
		j++
		idx++
	}

	return -1
}

func searchMatrix(matrix [][]int, target int) bool {
	row := len(matrix)
	col := len(matrix[0])

	left,right := 0, row*col-1

	for left <= right {
		mid := (left+right)/2
		i,j := idxMaker(mid,col)

		if matrix[i][j] == target{
			return true
		}else if matrix[i][j] < target{
			left = mid+1
		}else {
			right = mid-1
		}
	}
	return false
}

func idxMaker(mid, col int) (int,int){
	return mid/col, mid%col
}
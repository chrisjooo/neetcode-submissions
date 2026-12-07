func isValidSudoku(board [][]byte) bool {
	return validRow(board) && validCol(board) && valid3x3(board)
}

func validRow(board [][]byte) bool{
	for i := 0; i < len(board); i++ {
		row := board[i]
		mapByte := make(map[byte]int)
		for _,v := range row {
			if v != '.'{
				mapByte[v]++
				if mapByte[v] > 1{
					return false
				}
			}
		}
	}
	return true
}

func validCol(board [][]byte) bool{
	for i := 0; i < len(board[0]); i++ {
		mapByte := make(map[byte]int)
		for j := 0; j < len(board); j++ {
			if board[j][i] != '.'{
				v := board[j][i]
				mapByte[v]++
				if mapByte[v] > 1{
					return false
				}
			}
		}
	}
	return true
}

func valid3x3(board [][]byte) bool {
	row, col := 0,0
	for row < len(board) {
		mapByte := make(map[byte]int)
		for i:= 0; i < 3; i++{
			for j := 0; j < 3; j++ {
				if board[row+i][col+j] != '.'{
					val := board[row+i][col+j]
					mapByte[val]++
					if mapByte[val] > 1 {
						return false
					}
				}
			}
		}
		col += 3
		if row != 9 && col == 9{
			col = 0
			row +=3
		}
	}
	return true
}
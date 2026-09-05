func isValidSudoku(board [][]byte) bool {
	for row:=0; row<9;row++{
		seen := map[byte]bool{}
		for col:=0; col<9; col++{
			if board[row][col] == '.'{
				continue
			}

			if seen[board[row][col]]{
				return false
			}
			seen[board[row][col]] = true
		}
	}

	for col:=0; col<9; col++{
		seen := map[byte]bool{}
		for row:=0; row<9; row++{
			if board[row][col] == '.'{
				continue
			}

			if seen[board[row][col]]{
				return false
			}
			seen[board[row][col]] = true
		}
	}

	for square := 0; square < 9; square++{
		seen := map[byte]bool{}
		for i:=0; i<3; i++{
			for j:=0; j<3; j++{
				row := (square/3)*3 +i
				col := (square%3)*3 +j
				if board[row][col] == '.'{
					continue
				}

				if seen[board[row][col]]{
					return false
				}
				seen[board[row][col]] = true
			}
		}

	}

	return true
}

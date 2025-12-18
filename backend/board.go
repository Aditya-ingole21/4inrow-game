package main

const (
	Rows = 6
	Cols = 7
)

type Board [Rows][Cols]int

func (b *Board) IsValid(col int) bool {
	return col >= 0 && col < Cols && b[0][col] == 0
}

func (b *Board) Drop(col, player int) {
	for r := Rows - 1; r >= 0; r-- {
		if b[r][col] == 0 {
			b[r][col] = player
			return
		}
	}
}

func (b *Board) CheckWin(p int) bool {
	dirs := [][]int{{0,1},{1,0},{1,1},{1,-1}}
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			for _, d := range dirs {
				cnt := 0
				for i := 0; i < 4; i++ {
					rr := r + i*d[0]
					cc := c + i*d[1]
					if rr>=0 && rr<Rows && cc>=0 && cc<Cols && b[rr][cc]==p {
						cnt++
					}
				}
				if cnt == 4 {
					return true
				}
			}
		}
	}
	return false
}

func (b *Board) Full() bool {
	for c := 0; c < Cols; c++ {
		if b[0][c] == 0 {
			return false
		}
	}
	return true
}

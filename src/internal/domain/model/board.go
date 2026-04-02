package model

// GameBoard - модель игрового поля как целочисленная матрица 3x3
type GameBoard [3][3]int

// NewBoard создаёт новое пустое игровое поле
func NewBoard() GameBoard {
	return GameBoard{}
}

// IsCellEmpty проверяет, пуста ли клетка
func (b GameBoard) IsCellEmpty(row, col int) bool {
	return b[row][col] == 0
}

// SetCell устанавливает значение в клетку и возвращает новую доску
func (b GameBoard) SetCell(row, col, value int) GameBoard {
	newBoard := b
	newBoard[row][col] = value
	return newBoard
}

// IsFull проверяет, заполнена ли доска полностью
func (b GameBoard) IsFull() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b[i][j] == 0 {
				return false
			}
		}
	}
	return true
}

// CheckWinner проверяет, есть ли победитель
func (b GameBoard) CheckWinner() int {
	for i := 0; i < 3; i++ {
		if b[i][0] != 0 && b[i][0] == b[i][1] && b[i][1] == b[i][2] {
			return b[i][0]
		}
	}
	for j := 0; j < 3; j++ {
		if b[0][j] != 0 && b[0][j] == b[1][j] && b[1][j] == b[2][j] {
			return b[0][j]
		}
	}
	if b[0][0] != 0 && b[0][0] == b[1][1] && b[1][1] == b[2][2] {
		return b[0][0]
	}
	if b[0][2] != 0 && b[0][2] == b[1][1] && b[1][1] == b[2][0] {
		return b[0][2]
	}
	return 0
}

package main

import (
	"fmt"
)

const NUMBERS = "123456789"

func isValidColumn(board [][]byte, column int) bool {
	presence := make(map[byte]bool)
	for i := 0; i < 9; i++ {
		presence[NUMBERS[i]] = false
	}
	for row := 0; row < len(board); row++ {
		value := board[row][column]
		presented, exists := presence[value]
		if !exists {
			continue
		}
		if presented {
			// fmt.Printf("Column %d is invalid", column)
			return false
		}
		presence[value] = true
	}
	return true
}

func isValidRow(board [][]byte, row int) bool {
	presence := make(map[byte]bool)
	for i := 0; i < 9; i++ {
		presence[NUMBERS[i]] = false
	}
	for column := 0; column < len(board[0]); column++ {
		value := board[row][column]
		presented, exists := presence[value]
		if !exists {
			continue
		}
		if presented {
			// fmt.Printf("Row %d is invalid", row)
			return false
		}
		presence[value] = true
	}
	return true
}

func isValidSquare(board [][]byte, start_row int, start_column int) bool {
	presence := make(map[byte]bool)
	for i := 0; i < 9; i++ {
		presence[NUMBERS[i]] = false
	}

	for row := start_row; row < start_row+3; row++ {
		for column := start_column; column < start_column+3; column++ {
			value := board[row][column]
			presented, exists := presence[value]
			if !exists {
				continue
			}
			if presented {
				// fmt.Printf("Square %d %d is invalid", row, column)
				return false
			}
			presence[value] = true
		}
	}
	return true
}

func isValidSudoku(board [][]byte) bool {
	for row := 0; row < len(board); row++ {
		if !isValidRow(board, row) {
			fmt.Printf("Row %d is invalid", row)
			return false
		}
	}
	for column := 0; column < len(board); column++ {
		if !isValidColumn(board, column) {
			fmt.Printf("Column %d is invalid", column)
			return false
		}
	}

	for row := 0; row < len(board); row += 3 {
		for column := 0; column < len(board); column += 3 {
			if !isValidSquare(board, row, column) {
				fmt.Printf("Square %d %d is invalid", row, column)
				return false
			}
		}
	}
	return true
}

func getCellId(row_id int, colum_id int) int {
	return row_id*10 + colum_id
}

func getCellCandidates(board [][]byte, row_id int, colum_id int) []byte {
	candidate_map := make(map[byte]bool)
	for i := byte('1'); i <= byte('9'); i++ {
		candidate_map[i] = true
	}
	for r_id := range len(board) {
		cell := board[r_id][colum_id]
		delete(candidate_map, cell)
	}
	for c_id := range len(board) {
		cell := board[row_id][c_id]
		delete(candidate_map, cell)
	}
	square_row := (row_id / 3)
	square_column := (colum_id / 3)
	for r_id := square_row * 3; r_id < square_row*3+3; r_id++ {
		for c_id := square_column * 3; c_id < square_column*3+3; c_id++ {
			cell := board[r_id][c_id]
			delete(candidate_map, cell)
		}
	}
	candidates := make([]byte, 0)
	for c := range candidate_map {
		candidates = append(candidates, c)
	}
	return candidates
}

func getBestCellToGuessId(candidates map[int][]byte) int {
	min_candidates := 9
	best_cell_id := 0
	for cell_id, cell_candidates := range candidates {
		if len(cell_candidates) < min_candidates {
			best_cell_id = cell_id
			min_candidates = len(cell_candidates)
		}
	}
	return best_cell_id
}

func printBoard(board [][]byte) {
	for _, row := range board {
		for _, cell := range row {
			if cell == '.' {
				fmt.Printf(". ")
			} else {

				fmt.Printf("%d ", cell-'0')
			}
		}
		fmt.Println("")
	}
}

func solveSudoku(board [][]byte) {
	candidates := make(map[int][]byte)
	for row_id, row := range board {
		for colum_id, cell := range row {
			if cell != '.' {
				continue
			}
			cell_id := getCellId(row_id, colum_id)
			cell_candidates := getCellCandidates(board, row_id, colum_id)
			candidates[cell_id] = cell_candidates
			//fmt.Printf("%d %d has options %s\n", row_id, colum_id, cell_candidates)
		}
	}

	//fmt.Printf("%d cells to fill\n", len(candidates))
	printBoard(board)
	fmt.Println("")
	solved_board, err := solveBoard(board, candidates)
	if err != nil {
		panic(err)
	}
	//printBoard(solved_board)
	for x, row := range board {
		for y, _ := range row {
			board[x][y] = solved_board[x][y]
		}
	}
}

func getBoardCopy(board [][]byte) [][]byte {
	board_copy := make([][]byte, 0)
	for _, row := range board {
		r := make([]byte, 0)
		for _, v := range row {
			r = append(r, v)
		}
		board_copy = append(board_copy, r)
	}
	return board_copy
}

func getCandidateMapCopy(candidate_map map[int][]byte) map[int][]byte {
	candidate_map_copy := make(map[int][]byte, 0)
	for cell_id := range candidate_map {
		candidates_copy := make([]byte, 0)
		for _, candidate := range candidate_map[cell_id] {
			candidates_copy = append(candidates_copy, candidate)
		}
		candidate_map_copy[cell_id] = candidates_copy
	}
	return candidate_map_copy
}

func setBoardValue(board [][]byte, cell_id int, value byte) {
	row_id := cell_id / 10
	colum_id := cell_id % 10
	board[row_id][colum_id] = value
}

func dropCandidate(candidates []byte, candidate byte) []byte {
	for i, c := range candidates {
		if c == candidate {
			candidates[i] = candidates[len(candidates)-1]
			candidates = candidates[:len(candidates)-1]
			break
		}
	}
	return candidates
}

func removeCandidate(candidate_map map[int][]byte, cell_id int, candidate byte) error {
	row_id := cell_id / 10
	colum_id := cell_id % 10
	for empty_cell_id := range candidate_map {
		if empty_cell_id/10 == row_id {
			candidate_map[empty_cell_id] = dropCandidate(candidate_map[empty_cell_id], candidate)
		}
		if empty_cell_id%10 == colum_id {
			candidate_map[empty_cell_id] = dropCandidate(candidate_map[empty_cell_id], candidate)
		}

		if len(candidate_map[empty_cell_id]) == 0 {
			return fmt.Errorf("No candidates left for cell %d", empty_cell_id)
		}

		square_row := (row_id / 3)
		square_column := (colum_id / 3)
		for r_id := square_row * 3; r_id < square_row*3+3; r_id++ {
			for col_id := square_column * 3; col_id < square_column*3+3; col_id++ {
				other_id := getCellId(r_id, col_id)
				candidate_map[other_id] = dropCandidate(candidate_map[other_id], candidate)
				if len(candidate_map[other_id]) == 0 {
					return fmt.Errorf("No candidates left for cell %d", other_id)
				}
			}
		}

	}
	return nil
}

func solveBoard(board [][]byte, candidate_map map[int][]byte) ([][]byte, error) {
	if len(candidate_map) == 0 {
		return board, nil
	}

	cell_id := getBestCellToGuessId(candidate_map)
	fmt.Printf("Guessing %v of %v\n", cell_id, candidate_map[cell_id])

	for _, candidate := range candidate_map[cell_id] {
		board_copy := getBoardCopy(board)
		map_copy := getCandidateMapCopy(candidate_map)
		setBoardValue(board_copy, cell_id, candidate)

		delete(map_copy, cell_id)

		err := removeCandidate(map_copy, cell_id, candidate)
		if err != nil {
			continue
		}

		filled_board, err := solveBoard(board_copy, map_copy)
		if err == nil {
			return filled_board, nil
		}
	}
	return nil, fmt.Errorf("Unsolvable")
}

func main() {
	board := [][]byte{
		{'5', '3', '.', '.', '7', '.', '.', '.', '.'},
		{'6', '.', '.', '1', '9', '5', '.', '.', '.'},
		{'.', '9', '8', '.', '.', '.', '.', '6', '.'},
		{'8', '.', '.', '.', '6', '.', '.', '.', '3'},
		{'4', '.', '.', '8', '.', '3', '.', '.', '1'},
		{'7', '.', '.', '.', '2', '.', '.', '.', '6'},
		{'.', '6', '.', '.', '.', '.', '2', '8', '.'},
		{'.', '.', '.', '4', '1', '9', '.', '.', '5'},
		{'.', '.', '.', '.', '8', '.', '.', '7', '9'},
	}

	board = [][]byte{
		{'.', '.', '9', '7', '4', '8', '.', '.', '.'},
		{'7', '.', '.', '.', '.', '.', '.', '.', '.'},
		{'.', '2', '.', '1', '.', '9', '.', '.', '.'},
		{'.', '.', '7', '.', '.', '.', '2', '4', '.'},
		{'.', '6', '4', '.', '1', '.', '5', '9', '.'},
		{'.', '9', '8', '.', '.', '.', '3', '.', '.'},
		{'.', '.', '.', '8', '.', '3', '.', '2', '.'},
		{'.', '.', '.', '.', '.', '.', '.', '.', '6'},
		{'.', '.', '.', '2', '7', '5', '9', '.', '.'},
	}

	solveSudoku(board)
	printBoard(board)
	fmt.Printf("\n\nIs board valid ", isValidSudoku(board))

}

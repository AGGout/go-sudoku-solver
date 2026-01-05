package models

// StepType represents the type of step in the backtracking process
type StepType string

const (
	StepTypePlace     StepType = "PLACE"
	StepTypeBacktrack StepType = "BACKTRACK"
)

// SudokuStep represents a single step in the solving process
type SudokuStep struct {
	Row   int      `json:"row"`
	Col   int      `json:"col"`
	Value int      `json:"value"` // for PLACE: 1..9, for BACKTRACK: 0
	Type  StepType `json:"type"`
}

// SudokuRequest represents the request to solve a Sudoku puzzle
type SudokuRequest struct {
	Grid [][]int `json:"grid"`
}

// SudokuResponse represents the response from solving a Sudoku puzzle
type SudokuResponse struct {
	Solution [][]int       `json:"solution"`
	Solved   bool          `json:"solved"`
	Steps    []SudokuStep  `json:"steps"`
}

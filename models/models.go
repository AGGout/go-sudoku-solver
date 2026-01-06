package models

type StepType string

const (
	StepTypePlace     StepType = "PLACE"
	StepTypeBacktrack StepType = "BACKTRACK"
)

type SudokuStep struct {
	Row   int      `json:"row"`
	Col   int      `json:"col"`
	Value int      `json:"value"`
	Type  StepType `json:"type"`
}

type SudokuRequest struct {
	Grid [][]int `json:"grid"`
}

type SudokuResponse struct {
	Solution [][]int      `json:"solution"`
	Solved   bool         `json:"solved"`
	Steps    []SudokuStep `json:"steps"`
}

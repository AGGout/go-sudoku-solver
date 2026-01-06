package sudoku

import "github.com/aggout/sudoku-solver/models"

const (
	size     = 9
	boxSize  = 3 // 3x3 box size (sqrt of size)
	empty    = 0
)

// Position represents a position (row, column) in the grid
type Position struct {
	Row int
	Col int
}

// Problem is a Sudoku-specific implementation of the backtracking problem interface.
// Encapsulates all Sudoku rules and constraints.
type Problem struct {
	steps *[]models.SudokuStep
}

// NewProblem creates a new SudokuProblem with optional step recording
func NewProblem(steps *[]models.SudokuStep) *Problem {
	return &Problem{steps: steps}
}

// IsComplete checks if the puzzle is complete (no empty cells)
func (p *Problem) IsComplete(state [][]int) bool {
	_, found := p.FindNextPosition(state)
	return !found
}

// FindNextPosition finds the next empty cell in the grid
func (p *Problem) FindNextPosition(state [][]int) (Position, bool) {
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			if state[r][c] == empty {
				return Position{Row: r, Col: c}, true
			}
		}
	}
	return Position{}, false
}

// GetCandidates returns all possible numbers to try (1 to size)
func (p *Problem) GetCandidates(state [][]int, position Position) []int {
	candidates := make([]int, size)
	for i := 0; i < size; i++ {
		candidates[i] = i + 1
	}
	return candidates
}

// IsValid checks if placing a number at a position satisfies Sudoku constraints
func (p *Problem) IsValid(state [][]int, position Position, value int) bool {
	return !p.usedInRow(state, position.Row, value) &&
		!p.usedInCol(state, position.Col, value) &&
		!p.usedInBox(state, position.Row-position.Row%boxSize, position.Col-position.Col%boxSize, value)
}

// Place places a value at the given position
func (p *Problem) Place(state [][]int, position Position, value int) {
	state[position.Row][position.Col] = value
}

// Unplace removes a value from the given position
func (p *Problem) Unplace(state [][]int, position Position) {
	state[position.Row][position.Col] = empty
}

// RecordPlace records a placement step if step recording is enabled
func (p *Problem) RecordPlace(position Position, value int) {
	if p.steps != nil {
		*p.steps = append(*p.steps, models.SudokuStep{
			Row:   position.Row,
			Col:   position.Col,
			Value: value,
			Type:  models.StepTypePlace,
		})
	}
}

// RecordBacktrack records a backtrack step if step recording is enabled
func (p *Problem) RecordBacktrack(position Position) {
	if p.steps != nil {
		*p.steps = append(*p.steps, models.SudokuStep{
			Row:   position.Row,
			Col:   position.Col,
			Value: empty,
			Type:  models.StepTypeBacktrack,
		})
	}
}

// === Sudoku constraint checking helpers ===

func (p *Problem) usedInRow(grid [][]int, row, num int) bool {
	for c := 0; c < size; c++ {
		if grid[row][c] == num {
			return true
		}
	}
	return false
}

func (p *Problem) usedInCol(grid [][]int, col, num int) bool {
	for r := 0; r < size; r++ {
		if grid[r][col] == num {
			return true
		}
	}
	return false
}

func (p *Problem) usedInBox(grid [][]int, boxRow, boxCol, num int) bool {
	for r := 0; r < boxSize; r++ {
		for c := 0; c < boxSize; c++ {
			if grid[boxRow+r][boxCol+c] == num {
				return true
			}
		}
	}
	return false
}

package sudoku

import "github.com/aggout/sudoku-solver/models"

const (
	size    = 9
	boxSize = 3
	empty   = 0
)

type Position struct {
	Row int
	Col int
}

type Problem struct {
	steps *[]models.SudokuStep
}

func NewProblem(steps *[]models.SudokuStep) *Problem {
	return &Problem{steps: steps}
}

func (p *Problem) Reject(state [][]int) bool {
	return false
}

func (p *Problem) Accept(state [][]int) bool {
	_, found := p.First(state)
	return !found
}

func (p *Problem) First(state [][]int) (Position, bool) {
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			if state[r][c] == empty {
				return Position{Row: r, Col: c}, true
			}
		}
	}
	return Position{}, false
}

func (p *Problem) Candidates(state [][]int, position Position) []int {
	candidates := make([]int, size)
	for i := 0; i < size; i++ {
		candidates[i] = i + 1
	}
	return candidates
}

func (p *Problem) IsValid(state [][]int, position Position, value int) bool {
	return !p.usedInRow(state, position.Row, value) &&
		!p.usedInCol(state, position.Col, value) &&
		!p.usedInBox(state, position.Row-position.Row%boxSize, position.Col-position.Col%boxSize, value)
}

func (p *Problem) Place(state [][]int, position Position, value int) {
	state[position.Row][position.Col] = value
}

func (p *Problem) Unplace(state [][]int, position Position) {
	state[position.Row][position.Col] = empty
}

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

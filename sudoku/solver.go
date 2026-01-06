package sudoku

import (
	"errors"
	"github.com/aggout/sudoku-solver/backtracking"
	"github.com/aggout/sudoku-solver/models"
)

// Solver is the high-level Sudoku solver service
type Solver struct {
	solver *backtracking.Solver[[][]int, Position, int]
}

// NewSolver creates a new Sudoku solver
func NewSolver() *Solver {
	return &Solver{
		solver: backtracking.NewSolver[[][]int, Position, int](),
	}
}

// Solve solves a Sudoku puzzle.
// Does NOT mutate the input grid.
// Returns the solved grid and steps, or an error if the puzzle is invalid or unsolvable.
func (s *Solver) Solve(original [][]int, recordSteps bool) ([][]int, []models.SudokuStep, error) {
	if err := validate(original); err != nil {
		return nil, nil, err
	}

	grid := deepCopy(original)
	var steps []models.SudokuStep

	var problem *Problem
	if recordSteps {
		problem = NewProblem(&steps)
	} else {
		problem = NewProblem(nil)
	}

	solved := s.solver.Solve(grid, problem)
	if !solved {
		return nil, steps, nil // unsolvable but valid
	}

	return grid, steps, nil
}

// validate validates that the grid is a valid 9x9 Sudoku grid
func validate(grid [][]int) error {
	if grid == nil || len(grid) != size {
		return errors.New("grid must be 9x9")
	}
	for r := 0; r < size; r++ {
		if grid[r] == nil || len(grid[r]) != size {
			return errors.New("grid must be 9x9")
		}
		for c := 0; c < size; c++ {
			v := grid[r][c]
			if v < 0 || v > size {
				return errors.New("cell values must be 0..9")
			}
		}
	}
	return nil
}

// deepCopy creates a deep copy of a 2D int slice
func deepCopy(original [][]int) [][]int {
	copy := make([][]int, size)
	for i := 0; i < size; i++ {
		copy[i] = make([]int, size)
		for j := 0; j < size; j++ {
			copy[i][j] = original[i][j]
		}
	}
	return copy
}

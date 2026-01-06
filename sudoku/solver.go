package sudoku

import (
	"fmt"
	"github.com/aggout/sudoku-solver/backtracking"
	"github.com/aggout/sudoku-solver/models"
)

type Solver struct {
	solver *backtracking.Solver[[][]int, Position, int]
}

func NewSolver() *Solver {
	return &Solver{
		solver: backtracking.NewSolver[[][]int, Position, int](),
	}
}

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
		return nil, steps, nil
	}

	return grid, steps, nil
}

func validate(grid [][]int) error {
	if grid == nil || len(grid) != size {
		return fmt.Errorf("grid must be %dx%d", size, size)
	}
	for r := 0; r < size; r++ {
		if grid[r] == nil || len(grid[r]) != size {
			return fmt.Errorf("grid must be %dx%d", size, size)
		}
		for c := 0; c < size; c++ {
			v := grid[r][c]
			if v < 0 || v > size {
				return fmt.Errorf("cell values must be 0..%d", size)
			}
		}
	}
	return nil
}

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

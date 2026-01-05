package main

import (
	"testing"

	"github.com/aggout/sudoku-solver/sudoku"
)

func TestSudokuSolver(t *testing.T) {
	// Example Sudoku puzzle
	puzzle := [][]int{
		{5, 3, 0, 0, 7, 0, 0, 0, 0},
		{6, 0, 0, 1, 9, 5, 0, 0, 0},
		{0, 9, 8, 0, 0, 0, 0, 6, 0},
		{8, 0, 0, 0, 6, 0, 0, 0, 3},
		{4, 0, 0, 8, 0, 3, 0, 0, 1},
		{7, 0, 0, 0, 2, 0, 0, 0, 6},
		{0, 6, 0, 0, 0, 0, 2, 8, 0},
		{0, 0, 0, 4, 1, 9, 0, 0, 5},
		{0, 0, 0, 0, 8, 0, 0, 7, 9},
	}

	solver := sudoku.NewSolver()
	solution, steps, err := solver.Solve(puzzle, true)

	if err != nil {
		t.Fatalf("Error solving puzzle: %v", err)
	}

	if solution == nil {
		t.Fatal("Expected a solution but got nil")
	}

	if len(steps) == 0 {
		t.Fatal("Expected steps to be recorded")
	}

	// Verify first row is correct
	expected := []int{5, 3, 4, 6, 7, 8, 9, 1, 2}
	for i, v := range expected {
		if solution[0][i] != v {
			t.Errorf("Row 0, Col %d: expected %d, got %d", i, v, solution[0][i])
		}
	}

	t.Logf("Puzzle solved successfully with %d steps", len(steps))
}

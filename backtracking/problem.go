package backtracking

// Problem represents a generic backtracking problem.
// Type parameters:
//   - State: The state representation (e.g., [][]int for Sudoku)
//   - Position: The position/cell type (e.g., coordinates)
//   - Value: The value type to place at positions
type Problem[State, Position, Value any] interface {
	// IsComplete checks if the current state represents a complete solution
	IsComplete(state State) bool

	// FindNextPosition finds the next position to fill
	// Returns the position and true if found, or zero value and false if no empty positions remain
	FindNextPosition(state State) (Position, bool)

	// GetCandidates returns all candidate values to try at the given position
	GetCandidates(state State, position Position) []Value

	// IsValid checks if placing a value at a position is valid (satisfies constraints)
	IsValid(state State, position Position, value Value) bool

	// Place places a value at a position (mutates state)
	Place(state State, position Position, value Value)

	// Unplace removes a value from a position (mutates state during backtracking)
	Unplace(state State, position Position)

	// RecordPlace optionally records the placement step for visualization/debugging
	RecordPlace(position Position, value Value)

	// RecordBacktrack optionally records the backtrack step for visualization/debugging
	RecordBacktrack(position Position)
}

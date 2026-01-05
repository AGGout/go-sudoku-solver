package backtracking

// Solver is a generic backtracking solver that can solve any problem implementing Problem.
// This implements the classic backtracking algorithm pattern:
// 1. If complete, return success
// 2. Find next position to fill
// 3. Try all candidate values
// 4. For each valid candidate, place it and recurse
// 5. If recursion succeeds, return success
// 6. Otherwise, backtrack and try next candidate
// 7. If no candidates work, return failure
type Solver[State, Position, Value any] struct{}

// NewSolver creates a new generic backtracking solver
func NewSolver[State, Position, Value any]() *Solver[State, Position, Value] {
	return &Solver[State, Position, Value]{}
}

// Solve solves the backtracking problem.
// Returns true if a solution was found, false otherwise.
// The state will be mutated to contain the solution if one is found.
func (s *Solver[State, Position, Value]) Solve(state State, problem Problem[State, Position, Value]) bool {
	// Base case: check if we've found a complete solution
	if problem.IsComplete(state) {
		return true
	}

	// Find the next position to fill
	position, found := problem.FindNextPosition(state)
	if !found {
		// No more positions to fill
		return true
	}

	// Try all candidate values for this position
	for _, candidate := range problem.GetCandidates(state, position) {
		// Check if this candidate is valid (satisfies constraints)
		if problem.IsValid(state, position, candidate) {
			// Place the candidate
			problem.Place(state, position, candidate)
			problem.RecordPlace(position, candidate)

			// Recurse to solve the rest
			if s.Solve(state, problem) {
				return true // Solution found!
			}

			// Backtrack: this candidate didn't lead to a solution
			problem.Unplace(state, position)
			problem.RecordBacktrack(position)
		}
	}

	// No candidate worked, need to backtrack further
	return false
}

package backtracking

type Solver[State, Position, Value any] struct{}

func NewSolver[State, Position, Value any]() *Solver[State, Position, Value] {
	return &Solver[State, Position, Value]{}
}

func (s *Solver[State, Position, Value]) Solve(state State, problem Problem[State, Position, Value]) bool {
	if problem.IsComplete(state) {
		return true
	}

	position, found := problem.FindNextPosition(state)
	if !found {
		return true
	}

	for _, candidate := range problem.GetCandidates(state, position) {
		if problem.IsValid(state, position, candidate) {
			problem.Place(state, position, candidate)
			problem.RecordPlace(position, candidate)

			if s.Solve(state, problem) {
				return true
			}

			problem.Unplace(state, position)
			problem.RecordBacktrack(position)
		}
	}

	return false
}

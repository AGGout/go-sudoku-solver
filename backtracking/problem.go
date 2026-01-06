package backtracking

type Problem[State, Position, Value any] interface {
	IsComplete(state State) bool
	FindNextPosition(state State) (Position, bool)
	GetCandidates(state State, position Position) []Value
	IsValid(state State, position Position, value Value) bool
	Place(state State, position Position, value Value)
	Unplace(state State, position Position)
	RecordPlace(position Position, value Value)
	RecordBacktrack(position Position)
}

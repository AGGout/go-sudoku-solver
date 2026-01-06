package backtracking

type Problem[State, Position, Value any] interface {
	Reject(state State) bool
	Accept(state State) bool
	First(state State) (Position, bool)
	Candidates(state State, position Position) []Value
	IsValid(state State, position Position, value Value) bool
	Place(state State, position Position, value Value)
	Unplace(state State, position Position)
	RecordPlace(position Position, value Value)
	RecordBacktrack(position Position)
}

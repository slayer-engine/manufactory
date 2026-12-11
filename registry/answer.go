package registry

// State is which of the three answers an attribute gives. The zero
// state is Unknown, so an answer nobody filled in never claims a value.
type State int

// The three answers.
const (
	// Unknown is that the thing has the attribute and we cannot say
	// what it is. The answer carries the reason.
	Unknown State = iota
	// Known is the value, with where it came from.
	Known
	// NotApplicable is that the question means nothing for the thing.
	NotApplicable
)

// Basis is how a known value came to be known.
type Basis int

// The two bases. A value is measured or it is a modelling choice.
const (
	// Authored is a modelling choice, as conifer-profiles.yaml says of
	// itself.
	Authored Basis = iota + 1
	// Measured is a value taken from observation, with citations.
	Measured
)

// Provenance says where a known value came from.
type Provenance struct {
	Basis Basis
	// Cites are the citations of a measured value.
	Cites []string
	// By says who or what chose an authored value, or names the study
	// a derived one comes from.
	By string
}

// Answer is what an entry says of one attribute: known, unknown or not
// applicable. Value and From are set only when the state is Known;
// Reason only when it is Unknown.
type Answer[Value any] struct {
	State  State
	Value  Value
	From   Provenance
	Reason string
}

// KnownAnswer is a known value and where it came from.
func KnownAnswer[Value any](value Value, from Provenance) Answer[Value] {
	return Answer[Value]{State: Known, Value: value, From: from}
}

// UnknownAnswer is the answer of a thing that has the attribute and
// cannot say it, with the reason it cannot.
func UnknownAnswer[Value any](reason string) Answer[Value] {
	return Answer[Value]{State: Unknown, Reason: reason}
}

// NotApplicableAnswer is the answer of a thing the attribute means
// nothing for.
func NotApplicableAnswer[Value any]() Answer[Value] {
	return Answer[Value]{State: NotApplicable}
}

// Get is the value and whether it is known. An unknown or inapplicable
// answer gives the zero value and false.
func (answer Answer[Value]) Get() (Value, bool) {
	if answer.State != Known {
		var none Value
		return none, false
	}
	return answer.Value, true
}

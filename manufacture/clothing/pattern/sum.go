package pattern

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Sum is a size as an author writes it: a number, or a sum over measures
// and names, such as (chest + ease) / 4. A name may hold a hyphen, so a
// minus sign has a space on both sides.
type Sum string

// UnmarshalYAML takes a plain number or words.
func (sum *Sum) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("%w: line %d: a size is a number or a sum", ErrPattern, node.Line)
	}
	*sum = Sum(node.Value)
	return nil
}

// reader works out one sum.
type reader struct {
	words []string
	names Finder
}

// split is a sum's words: numbers, names and signs.
func split(sum string) []string {
	for _, sign := range []string{"(", ")", "*", "/", "+", ","} {
		sum = strings.ReplaceAll(sum, sign, " "+sign+" ")
	}
	return strings.Fields(sum)
}

// Of is what the sum comes to, given what each name stands for.
func (sum Sum) Of(names Finder) (float64, error) {
	read := &reader{words: split(string(sum)), names: names}
	value, err := read.added()
	if err == nil && len(read.words) > 0 {
		err = fmt.Errorf("%w: %q is left over", ErrPattern, strings.Join(read.words, " "))
	}
	if err == nil && (math.IsNaN(value) || math.IsInf(value, 0)) {
		err = fmt.Errorf("%w: it comes to no number", ErrPattern)
	}
	if err != nil {
		return 0, fmt.Errorf("the sum %q: %w", sum, err)
	}
	return value, nil
}

// next takes the next word when it is one of those given.
func (read *reader) next(signs ...string) string {
	for _, sign := range signs {
		if len(read.words) > 0 && read.words[0] == sign {
			read.words = read.words[1:]
			return sign
		}
	}
	return ""
}

// added is a run of things added and taken away.
func (read *reader) added() (float64, error) {
	total, err := read.scaled()
	for err == nil {
		sign := read.next("+", "-")
		if sign == "" {
			return total, nil
		}
		var more float64
		if more, err = read.scaled(); sign == "-" {
			more = -more
		}
		total += more
	}
	return 0, err
}

// scaled is a run of things multiplied and divided.
func (read *reader) scaled() (float64, error) {
	total, err := read.one()
	for err == nil {
		sign := read.next("*", "/")
		if sign == "" {
			return total, nil
		}
		var by float64
		if by, err = read.one(); sign == "/" {
			by = 1 / by
		}
		total *= by
	}
	return 0, err
}

// one is a number, a name, a sum in brackets, or the least or most of two.
func (read *reader) one() (float64, error) {
	if len(read.words) == 0 {
		return 0, fmt.Errorf("%w: it stops short", ErrPattern)
	}
	word := read.words[0]
	read.words = read.words[1:]
	switch word {
	case "(":
		return read.closed()
	case "-":
		value, err := read.one()
		return -value, err
	case "min", "max":
		return read.lesser(word == "min")
	case "root":
		value, err := read.one()
		return math.Sqrt(value), err
	}
	if value, err := strconv.ParseFloat(word, 64); err == nil {
		return value, nil
	}
	if name, minus := strings.CutPrefix(word, "-"); minus {
		value, err := read.names(name)
		return -value, err
	}
	return read.names(word)
}

// closed is a sum up to its closing bracket.
func (read *reader) closed() (float64, error) {
	value, err := read.added()
	if err == nil && read.next(")") == "" {
		err = fmt.Errorf("%w: a bracket is not closed", ErrPattern)
	}
	return value, err
}

// lesser is the least or the most of two sums in brackets.
func (read *reader) lesser(least bool) (float64, error) {
	if read.next("(") == "" {
		return 0, fmt.Errorf("%w: min and max take two sums in brackets", ErrPattern)
	}
	one, err := read.added()
	if err != nil {
		return 0, err
	}
	if read.next(",") == "" {
		return 0, fmt.Errorf("%w: min and max take two sums", ErrPattern)
	}
	two, err := read.closed()
	if least {
		return min(one, two), err
	}
	return max(one, two), err
}

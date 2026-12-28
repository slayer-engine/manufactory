package cage

import (
	"fmt"
	"math"
	"slices"
)

// matrix is a square symmetric table of numbers, most of them nought.
type matrix []map[int]float64

// newMatrix is a table of noughts.
func newMatrix(count int) matrix {
	rows := make(matrix, count)
	for i := range rows {
		rows[i] = map[int]float64{}
	}
	return rows
}

// square adds the square of a sum of shares, weighed.
func (rows matrix) square(sum tally, weight float64) {
	for i, row := range sum.from {
		for k, column := range sum.from {
			rows[row][column] += weight * sum.share[i] * sum.share[k]
		}
	}
}

// envelope is the triangular root of a table, by Cholesky. Each row is kept
// from its first number that is not nought to the diagonal, and the rows are
// in an order that keeps them short.
type envelope struct {
	order, place []int
	first        []int
	rows         [][]float64
}

// order numbers the points outward from one at an edge, and backward, after
// Cuthill and McKee 1969 and George 1971.
func (rows matrix) order() []int {
	seen := make([]bool, len(rows))
	order := make([]int, 0, len(rows))
	for start := range rows {
		if seen[start] {
			continue
		}
		far := rows.walk(start, make([]bool, len(rows)))
		order = append(order, rows.walk(far[len(far)-1], seen)...)
	}
	slices.Reverse(order)
	return order
}

// walk visits all that can be reached from a point, nearest first, and among
// equals the least joined first.
func (rows matrix) walk(start int, seen []bool) []int {
	seen[start] = true
	found := []int{start}
	for at := 0; at < len(found); at++ {
		var next []int
		for near := range rows[found[at]] {
			if !seen[near] {
				seen[near] = true
				next = append(next, near)
			}
		}
		slices.SortFunc(next, func(a, b int) int {
			if len(rows[a]) != len(rows[b]) {
				return len(rows[a]) - len(rows[b])
			}
			return a - b
		})
		found = append(found, next...)
	}
	return found
}

// factor finds the root of the table.
func (rows matrix) factor() (envelope, error) {
	root := envelope{order: rows.order(), place: make([]int, len(rows)),
		first: make([]int, len(rows)), rows: make([][]float64, len(rows))}
	for at, point := range root.order {
		root.place[point] = at
	}
	for at, point := range root.order {
		root.first[at] = at
		for near := range rows[point] {
			root.first[at] = min(root.first[at], root.place[near])
		}
		root.rows[at] = make([]float64, at-root.first[at]+1)
		for near, value := range rows[point] {
			if root.place[near] <= at {
				root.rows[at][root.place[near]-root.first[at]] = value
			}
		}
	}
	for at := range root.rows {
		if !root.reduce(at) {
			return envelope{}, fmt.Errorf(
				"cage: point %d is not held by anything", root.order[at])
		}
	}
	return root, nil
}

// reduce turns one row of the table into a row of its root, given the rows
// before it. It is false when the table has no root.
func (root envelope) reduce(at int) bool {
	row, first := root.rows[at], root.first[at]
	for column := first; column < at; column++ {
		other, start := root.rows[column], root.first[column]
		from := max(first, start)
		sum := dot(row[from-first:column-first], other[from-start:column-start])
		row[column-first] = (row[column-first] - sum) / other[column-start]
	}
	last := row[at-first] - dot(row[:at-first], row[:at-first])
	if last <= 0 || math.IsNaN(last) {
		return false
	}
	row[at-first] = math.Sqrt(last)
	return true
}

// dot is the sum of the products of two equal runs of numbers.
func dot(first, second []float64) float64 {
	second = second[:len(first)]
	sum := 0.0
	for i, value := range first {
		sum += value * second[i]
	}
	return sum
}

// solve finds the numbers whose table product is given.
func (root envelope) solve(side []float64) []float64 {
	work := make([]float64, len(side))
	for at, point := range root.order {
		row, first := root.rows[at], root.first[at]
		sum := dot(row[:at-first], work[first:at])
		work[at] = (side[point] - sum) / row[at-first]
	}
	for at := len(work) - 1; at >= 0; at-- {
		row, first := root.rows[at], root.first[at]
		work[at] /= row[at-first]
		for k := range at - first {
			work[first+k] -= work[at] * row[k]
		}
	}
	made := make([]float64, len(side))
	for at, point := range root.order {
		made[point] = work[at]
	}
	return made
}

package algorithm

import (
	"math"

	"push_swap/instructions"
	"push_swap/stack"
)

func InsertBackToA(a, b *stack.Stack) {
	for b.Len() > 0 {
		if b.Len() == 0 {
			return
		}
		x := b.Values[0]

		index := FindInsertIndex(a, x)

		RotateAToIndex(a, index)

		instructions.Pa(a, b)
	}

	FinalRotate(a)
}

func FindInsertIndex(a *stack.Stack, x int) int {
	bestIndex := -1
	bestValue := math.MaxInt

	for i, value := range a.Values {
		if value > x && value < bestValue {
			bestValue = value
			bestIndex = i
		}
	}

	if bestIndex == -1 {
		// x is biggest or smallest
		return MinIndex(a)
	}

	return bestIndex
}

func RotateAToIndex(a *stack.Stack, index int) {
	if index <= a.Len()/2 {
		for i := 0; i < index; i++ {
			instructions.Ra(a)
		}
	} else {
		for i := 0; i < a.Len()-index; i++ {
			instructions.Rra(a)
		}
	}
}

func FinalRotate(a *stack.Stack) {
	minIndex := MinIndex(a)
	RotateAToIndex(a, minIndex)
}

func MinIndex(a *stack.Stack) int {
	minVal := a.Values[0]
	minIndex := 0

	for i, v := range a.Values {
		if v < minVal {
			minVal = v
			minIndex = i
		}
	}

	return minIndex
}

// the three in stack a

func SortThree(a *stack.Stack) {
	v := a.Values

	if a.Len() == 2 {
		if v[0] > v[1] {
			instructions.Sa(a)
		}
		return
	}
	// Cases for ascending order (smallest on top)
	if v[0] > v[1] && v[0] > v[2] { // largest on top
		// [3,1,2] or [3,2,1]
		if v[1] > v[2] {
			// [3,2,1] -> need [1,2,3]
			instructions.Ra(a) // [2,1,3]
			instructions.Sa(a) // [1,2,3]
		} else {
			// [3,1,2] -> need [1,2,3]
			instructions.Ra(a) // [1,2,3]
		}
	} else if v[1] > v[0] && v[1] > v[2] { // largest in middle
		// [2,3,1] or [1,3,2]
		if v[0] > v[2] {
			// [2,3,1] -> need [1,2,3]
			instructions.Rra(a) // [1,2,3]
		} else {
			// [1,3,2] -> need [1,2,3]
			instructions.Sa(a)  // [3,1,2]
			instructions.Rra(a) // [1,2,3]
		}
	} else if v[2] > v[0] && v[2] > v[1] { // largest at bottom
		// [2,1,3] or [1,2,3]
		if v[0] > v[1] {
			// [2,1,3] -> need [1,2,3]
			instructions.Sa(a) // [1,2,3]
		}
	}
	// [1,2,3] is already sorted
}

func Sort(a, b *stack.Stack) {
	if a.Len() <= 1 {
		return
	}
	// push everything except 3 to B
	for a.Len() > 3 {
		instructions.Pb(a, b)
	}
	// sort the remaining 3 in A
	SortThree(a)
	// insert back from B
	InsertBackToA(a, b)
}

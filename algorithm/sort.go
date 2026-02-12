package algorithm

import ("push_swap/stack"
"push_swap/instructions"
"math")

func InsertBackToA(a, b *stack.Stack) {
	for b.Len() > 0 {
		if b.Len() == 0 {
    return
}
x := b.Values[0]


		index := FindInsertIndex(a,x)

		RotateAToIndex(a, index)

		instructions.Pa(a,b)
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

    if v[0] > v[1] && v[0] < v[2] {
        instructions.Sa(a)
    } else if v[0] > v[1] && v[1] > v[2] {
        instructions.Sa(a)
        instructions.Rra(a)
    } else if v[0] > v[2] && v[1] < v[2] {
        instructions.Ra(a)
    } else if v[0] < v[2] && v[1] > v[2] {
        instructions.Sa(a)
        instructions.Ra(a)
    } else if v[0] < v[1] && v[0] > v[2] {
        instructions.Rra(a)
    }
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

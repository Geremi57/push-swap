package instructions

import "push_swap/stack"

func PB(a, b *stack.Stack) {
    if val, ok := a.Pop(); ok {
        b.Push(val)
    }
}

package instructions

import "push_swap/stack" 

func PA(a, b *stack.Stack) {
    if val, ok := b.Pop(); ok {
        a.Push(val)
    }
}

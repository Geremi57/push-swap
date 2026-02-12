package instructions

import ("push_swap/stack" 
"fmt")

func Pb(a, b *stack.Stack) {
    val, ok := a.Pop()
    if !ok { return }
    b.Push(val)
    fmt.Println("pb") // optional
    fmt.Println(*b)
	fmt.Printf("This is stack B: %v\n", *b)

}


package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"

    "push_swap/instructions"
    "push_swap/stack"
)

func main() {
    a := &stack.Stack{Values: []int{3, 2, 1}}
    b := &stack.Stack{}

    scanner := bufio.NewScanner(os.Stdin)
    fmt.Println("Enter commands:")
    for scanner.Scan() {
        cmd := strings.TrimSpace(scanner.Text())
        switch cmd {
        case "pa":
            instructions.PA(a, b)
        case "pb":
            instructions.PB(a, b)
        default:
            fmt.Println("Unknown command:", cmd)
        }
        fmt.Println("A:", a.Values, "B:", b.Values)
    }
}

package main

import (
    // "bufio"
    "fmt"
    "os"
    "strings"
    "strconv"

    "push_swap/algorithm"
    // "push_swap/instructions"
    "push_swap/stack"
)

func parseInput(input string) ([]int, error) {
	fields := strings.Fields(input)

	values := []int{}
	seen := make(map[int]bool)

	for _, f := range fields {
		num, err := strconv.Atoi(f)
		if err != nil {
			return nil, err
		}

		if seen[num] {
			return nil, fmt.Errorf("duplicate")
		}

		seen[num] = true
		values = append(values, num)
	}

	return values, nil
}


func main() {
if len(os.Args) < 2 {
		return
	}

	// Parse input
    input := strings.Join(os.Args[1:], " ")
	values, err := parseInput(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		return
	}

	a := stack.NewStack(values)
	b := stack.NewStack([]int{})

	if a.IsSorted(){
		return
	}
	algorithm.Sort(a, b)
    fmt.Println(a.Len())
    fmt.Println(*a)
    fmt.Println(*b)
}

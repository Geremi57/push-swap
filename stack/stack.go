package stack

type Stack struct {
    Values []int
}


func NewStack(values []int) *Stack {
	return &Stack{
		Values: values,
	}
}

func (s *Stack) Push(val int) {
    s.Values = append([]int{val}, s.Values...)
}

func (s *Stack) Pop() (int, bool) {
    if len(s.Values) == 0 {
        return 0, false
    }
    top := s.Values[0]
    s.Values = s.Values[1:]
    return top, true
}

func (s *Stack) Len() int {
    return len(s.Values)
}

package algorithm

import (
    "push_swap/stack"
    "sort"
    "math"
)

// InstructionSet holds all the instruction functions
type InstructionSet struct {
    Sa  func(*stack.Stack)
    Sb  func(*stack.Stack)
    Ss  func(*stack.Stack, *stack.Stack)
    Pa  func(*stack.Stack, *stack.Stack)
    Pb  func(*stack.Stack, *stack.Stack)
    Ra  func(*stack.Stack)
    Rb  func(*stack.Stack)
    Rr  func(*stack.Stack, *stack.Stack)
    Rra func(*stack.Stack)
    Rrb func(*stack.Stack)
    Rrr func(*stack.Stack, *stack.Stack)
}

// ==================== MAIN SORT FUNCTION ====================

func SortWithInstructions(a, b *stack.Stack, ins *InstructionSet) {
    if a.Len() <= 1 {
        return
    }
    
    // Check if already sorted
    if isSorted(a) {
        return
    }
    
    // Use circular sort for small sets (≤5)
    if a.Len() <= 5 {
        circularSort(a, b, ins)
        return
    }
    
    // Use optimized algorithm for large sets
    sortLarge(a, b, ins)
}

// ==================== CIRCULAR SORT FOR SMALL SETS (≤5) ====================

// ==================== CIRCULAR SORT FOR SMALL SETS (≤5) ====================

func circularSort(a, b *stack.Stack, ins *InstructionSet) {
    // Handle different sizes optimally
    if a.Len() == 2 {
        if a.Values[0] > a.Values[1] {
            ins.Sa(a)
        }
        return
    }
    
    if a.Len() == 3 {
        sortThree(a, ins)
        return
    }
    
    // For 4-5 numbers, use the optimized approach
    // Push all but 3 to B
    for a.Len() > 3 {
        ins.Pb(a, b)
    }
    
    // Sort the 3 remaining in A
    sortThree(a, ins)
    
    // Insert back from B
    for b.Len() > 0 {
        // Find where to insert the top of B
        targetIdx := findInsertIndexCircular(a, b.Values[0])
        
        // Rotate A to that position
        rotateAToTop(a, targetIdx, ins)
        
        // Push from B to A
        ins.Pa(a, b)
    }
    
    // Final rotation to put smallest on top
    finalRotate(a, ins)
}

// findInsertIndexCircular finds where x should be inserted in a circularly sorted stack
func findInsertIndexCircular(a *stack.Stack, x int) int {
    if a.Len() == 0 {
        return 0
    }
    
    // Find the position where x fits between two consecutive elements
    for i := 0; i < a.Len()-1; i++ {
        if a.Values[i] < x && x < a.Values[i+1] {
            return i + 1
        }
    }
    
    // If x is smaller than all or larger than all
    if x < a.Values[0] {
        return 0
    }
    return a.Len()
}

// ==================== LARGE SET SORT (ORIGINAL OPTIMIZED) ====================

func sortLarge(a, b *stack.Stack, ins *InstructionSet) {
    pushToB(a, b, ins)
    insertBack(a, b, ins)
    finalRotate(a, ins)
}

func pushToB(a, b *stack.Stack, ins *InstructionSet) {
    median := calculateMedian(a)
    rotated := 0
    maxIterations := a.Len() * 10 // Safety net
    iterations := 0
    
    for a.Len() > 3 && iterations < maxIterations {
        iterations++
        
        if a.Values[0] > median {
            ins.Pb(a, b)
            rotated = 0
        } else {
            ins.Ra(a)
            rotated++
            
            // If we've rotated through all elements without pushing, recalculate median
            if rotated >= a.Len() {
                median = calculateMedian(a)
                rotated = 0
            }
        }
        
        // Recalculate median occasionally
        if a.Len()%10 == 0 && a.Len() > 0 {
            median = calculateMedian(a)
            rotated = 0
        }
    }
    
    // Fallback if something went wrong
    if iterations >= maxIterations {
        // Just push everything to B
        for a.Len() > 3 {
            ins.Pb(a, b)
        }
    }
    
    sortThree(a, ins)
}

func insertBack(a, b *stack.Stack, ins *InstructionSet) {
    for b.Len() > 0 {
        bestIdx := findBestElement(a, b)
        rotateBToTop(b, bestIdx, ins)
        
        targetIdx := findInsertIndex(a, b.Values[0])
        rotateAToTop(a, targetIdx, ins)
        
        ins.Pa(a, b)
    }
}

// ==================== COMMON SORTING FUNCTIONS ====================

func sortThree(a *stack.Stack, ins *InstructionSet) {
    v := a.Values
    if v[0] < v[1] && v[1] < v[2] {
        return
    }
    if v[0] > v[1] && v[1] > v[2] {
        ins.Sa(a)
        ins.Rra(a)
    } else if v[0] > v[1] && v[0] < v[2] {
        ins.Sa(a)
    } else if v[0] < v[1] && v[0] > v[2] {
        ins.Rra(a)
    } else if v[0] > v[2] && v[1] < v[2] {
        ins.Ra(a)
    } else if v[0] < v[2] && v[1] > v[2] {
        ins.Sa(a)
        ins.Ra(a)
    }
}

// ==================== ROTATION HELPERS ====================

func rotateAToTop(a *stack.Stack, idx int, ins *InstructionSet) {
    if idx == 0 || a.Len() == 0 {
        return
    }
    if idx <= a.Len()/2 {
        for i := 0; i < idx; i++ {
            ins.Ra(a)
        }
    } else {
        for i := 0; i < a.Len()-idx; i++ {
            ins.Rra(a)
        }
    }
}

func rotateBToTop(b *stack.Stack, idx int, ins *InstructionSet) {
    if idx == 0 || b.Len() == 0 {
        return
    }
    if idx <= b.Len()/2 {
        for i := 0; i < idx; i++ {
            ins.Rb(b)
        }
    } else {
        for i := 0; i < b.Len()-idx; i++ {
            ins.Rrb(b)
        }
    }
}

func finalRotate(a *stack.Stack, ins *InstructionSet) {
    minIdx := findMinIndex(a)
    rotateAToTop(a, minIdx, ins)
}

// ==================== HELPER FUNCTIONS ====================

func calculateMedian(s *stack.Stack) int {
    if s.Len() == 0 {
        return 0
    }
    temp := make([]int, s.Len())
    copy(temp, s.Values)
    sort.Ints(temp)
    return temp[len(temp)/2]
}

func findMinIndex(a *stack.Stack) int {
    if a.Len() == 0 {
        return 0
    }
    minVal := a.Values[0]
    minIdx := 0
    for i, v := range a.Values {
        if v < minVal {
            minVal = v
            minIdx = i
        }
    }
    return minIdx
}

func findInsertIndex(a *stack.Stack, x int) int {
    if a.Len() == 0 {
        return 0
    }
    if x < a.Values[0] {
        return 0
    }
    if x > a.Values[a.Len()-1] {
        return a.Len()
    }
    for i := 0; i < a.Len()-1; i++ {
        if a.Values[i] < x && x < a.Values[i+1] {
            return i + 1
        }
    }
    return 0
}

func calculateCost(a, b *stack.Stack, bIdx int) int {
    bCost := bIdx
    if bIdx > b.Len()/2 {
        bCost = b.Len() - bIdx
    }
    
    insertIdx := findInsertIndex(a, b.Values[bIdx])
    aCost := insertIdx
    if insertIdx > a.Len()/2 {
        aCost = a.Len() - insertIdx
    }
    return bCost + aCost
}

func findBestElement(a, b *stack.Stack) int {
    if b.Len() == 0 {
        return 0
    }
    bestIdx := 0
    minCost := math.MaxInt32
    for i := range b.Values {
        cost := calculateCost(a, b, i)
        if cost < minCost {
            minCost = cost
            bestIdx = i
        }
    }
    return bestIdx
}

// ==================== UTILITY FUNCTIONS ====================

func isSorted(s *stack.Stack) bool {
    for i := 0; i < s.Len()-1; i++ {
        if s.Values[i] > s.Values[i+1] {
            return false
        }
    }
    return true
}

// ==================== OPTIMIZER ====================

func OptimizeInstructions(instructions []string) []string {
    optimized := []string{}
    i := 0
    for i < len(instructions) {
        if i < len(instructions)-1 {
            if instructions[i] == "ra" && instructions[i+1] == "rb" {
                optimized = append(optimized, "rr")
                i += 2
                continue
            }
            if instructions[i] == "rra" && instructions[i+1] == "rrb" {
                optimized = append(optimized, "rrr")
                i += 2
                continue
            }
            if instructions[i] == "sa" && instructions[i+1] == "sb" {
                optimized = append(optimized, "ss")
                i += 2
                continue
            }
        }
        optimized = append(optimized, instructions[i])
        i++
    }
    return optimized
}

func RemoveRedundancies(instructions []string) []string {
    result := []string{}
    for i := 0; i < len(instructions); i++ {
        if i < len(instructions)-1 {
            if (instructions[i] == "ra" && instructions[i+1] == "rra") ||
               (instructions[i] == "rra" && instructions[i+1] == "ra") ||
               (instructions[i] == "sa" && instructions[i+1] == "sa") ||
               (instructions[i] == "pb" && instructions[i+1] == "pa") ||
               (instructions[i] == "pa" && instructions[i+1] == "pb") {
                i += 2
                continue
            }
        }
        result = append(result, instructions[i])
    }
    return result
}
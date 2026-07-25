func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}

func maxArea(heights []int) int {
    maxArea := 0
    right := len(heights) - 1
    left := 0
    for left < right {
        r := heights[right]
        l := heights[left]

        maxArea = max(maxArea, min(r, l) * (right - left))
        if r < l {
            right--
        } else {
            left++
        }
    }
    return maxArea
}

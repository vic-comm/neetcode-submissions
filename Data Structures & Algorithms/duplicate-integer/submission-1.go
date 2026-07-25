func hasDuplicate(nums []int) bool {
    seen := make(map[int]struct{})
    for _, i := range nums {
        if _, ok := seen[i]; !ok {
            seen[i] = struct{}{}
        } else {
            return true
        }
    }
    return false
}

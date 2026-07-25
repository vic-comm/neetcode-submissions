import ("slices")
func hasDuplicate(nums []int) bool {
    hash := []int{}
    for _, i := range nums {
        if slices.Contains(hash, i) {
            return true
        } else {
            hash  = append(hash, i)
        }
    }
    return false
}

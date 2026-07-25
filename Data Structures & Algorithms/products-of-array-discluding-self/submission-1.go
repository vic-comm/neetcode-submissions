func productExceptSelf(nums []int) []int {
    result := make([]int, len(nums))
    result[0] = 1    
    runningSuffix := 1
    for i := 1; i < len(nums); i++ {
        result[i] = nums[i-1] * result[i-1] 
    }
    for x := len(nums)-1; x >= 0; x-- {
        result[x] = runningSuffix * result[x]
        runningSuffix = runningSuffix * nums[x]
    } 
    return result
}

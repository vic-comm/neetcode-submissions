class Solution:
    def findDuplicate(self, nums: List[int]) -> int:
        for i in range(len(nums)):
            n = nums[abs(nums[i]) - 1]
            if n < 0:
                return abs(nums[i])
            nums[abs(nums[i]) - 1] = n * -1
class Solution:
    def twoSum(self, nums: List[int], target: int) -> List[int]:
        hash = {}
        for i in range(len(nums)):
            d = target - nums[i]
            if not d in hash:
                hash[nums[i]] = i
            else:
                return [hash[d], i]


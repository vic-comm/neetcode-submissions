class Solution:
    def maxArea(self, heights: List[int]) -> int:
        max_area = 0
        left = 0
        right = len(heights) - 1
        while left < right:
            r = heights[right]
            l = heights[left]
            if min(r, l) * (right-left) > max_area:
                max_area = min(r, l) * (right-left)
            if r < l:
                right -= 1
            else:
                left += 1
        return max_area

        
class Solution:
    def twoSum(self, nums: list[int], target: int) -> list[int]:
        diff_map : dict[int, int] = {}
        diff : int = 0
        for i, num in enumerate(nums):
            diff = target - num
            if diff in diff_map:
                return [diff_map[diff], i]
            diff_map[num] = i
        return [-1, -1]

s = Solution()
print(s.twoSum([2,7,11,15], 18))
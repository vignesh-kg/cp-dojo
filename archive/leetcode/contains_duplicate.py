class Solution:
    def hasDuplicate(self, nums: list[int]) -> bool:
        #return len(nums) != len(set(nums))
        seen : set[int] = set()
        for num in nums:
            if num in seen:
                return True
            seen.add(num)
        return False

s = Solution()
print(s.hasDuplicate([1,2,3,3]))
class Solution:
    def groupAnagrams(self, strs: List[str]) -> List[List[str]]:
        anag = {}
        for i in range(len(strs)):
            a = "".join(sorted(strs[i]))
            if a not in anag:
                anag[a] = []
            anag[a].append(strs[i])
        return list(anag.values())


        
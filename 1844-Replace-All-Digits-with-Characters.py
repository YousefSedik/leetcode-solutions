class Solution:
    def replaceDigits(self, s: str) -> str:
        result = ['0'] * int(len(s))
        for i in range(0, len(s), 2):
            result[i] = s[i] 
            if (i+1 < len(s)):
                result[i+1] = chr(ord(s[i]) + int(s[i+1])) 

        return ''.join(result)
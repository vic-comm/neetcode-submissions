func removeNonAlphanumeric(s string) string {
	var result strings.Builder
	for i := 0; i < len(s); i++ {
		b := s[i]
        if ('A' <= b && b <= 'Z') {
            b += 'a' - 'A'
        }
		if ('a' <= b && b <= 'z') || ('0' <= b && b <= '9') {
			result.WriteByte(b)
		}
	}
	return result.String()
}

func isPalindrome(s string) bool {
	sn := removeNonAlphanumeric(s)
    left := 0
    right := len(sn)-1
    for left < right {
        if sn[right] != sn[left] {
            return false
        }
        right--
        left++
    }
    return true
}

func isAnagram(s string, t string) bool {
    if len(s) != len(t) {
        return false
    }
    cs := make(map[rune]int)
    for _, i := range s {
        cs[i]++
    }

    for _, i := range t {
        cs[i]--

        if cs[i] < 0 {
            return false
        }
    }
    return true
}

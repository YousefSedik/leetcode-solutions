func checkString(s string) bool {
    bFound := false
    res := true 
    for i := 0; i < len(s); i++{
        if s[i] == 'b'{
            bFound = true
        } else {
            if bFound {
                res = false
            }
        }
    }
    return res
}
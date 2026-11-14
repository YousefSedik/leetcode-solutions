func minimumSumSubarray(nums []int, l int, r int) int {
    minSum := math.MaxInt
	validAnswerFlag := false
    for i := l; i <= r; i++{
        sum := 0
        for j := 0; j < len(nums); j++{
            if j < i {
                sum += nums[j]
            } else {
                sum += nums[j]
                sum -= nums[j - i]
               
            }
            if sum > 0 && j >= i -1{
                minSum = min(minSum, sum)  
				validAnswerFlag = true
            }   
        }
    }
	if validAnswerFlag{
	    return minSum 
	} 
	return -1
}
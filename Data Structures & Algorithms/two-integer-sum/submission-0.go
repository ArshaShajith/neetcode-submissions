func twoSum(nums []int, target int) []int {
    hm := make(map[int]int)

	for i, num := range(nums){

		_, ok:= hm[num]

		if ok {
			return []int{hm[num], i}
		}
		hm[target-num]=i
	}
	return nil
}

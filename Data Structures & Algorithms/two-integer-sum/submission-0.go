func twoSum(nums []int, target int) []int {

    //TARGET = 7
    result := make(map[int]int)
    for i, val := range nums {       
        // 7 - 3 = 4
        // 7 - 4 = 3
        diff := target - val

        //IS exist in array?
        // 4
        if idx, found := result[diff]; found {
            return []int{idx, i}
        }

        // if not exist simpan value yang gak match ke memory
        // [4]
        result[val] = i
    }
    return nil
}

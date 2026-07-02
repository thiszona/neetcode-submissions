func groupAnagrams(strs []string) [][]string {


    // define groups for resullt
    // this is represented locker room 
    // each locker or group only accept a-z 
    groups := make(map[[26]byte][]string)

    // check every value array is identical or not 
    for _, val := range strs {

        // this is counter expect like
        // [0, 1, 1, 0, ...]
        var count [26]byte

        for i := 0; i < len(val); i++ {
            count[val[i]-'a']++
        }

        // this is check whitout if else becouse we now locker room is exist or not with array key
        // expected check if like same anagrame with diff pharse is a
        // [0, 1, 1, 0, ....]
        // [0, 1, 1, 0, ....]
        // then if same count insert the value to locker  
        groups[count] = append(groups[count], val)
    }

    // after that prepare locker to result for display
    result := make([][]string, 0, len(groups))

    for _, val := range groups {
        result = append(result, val)
    }
    return result 
}

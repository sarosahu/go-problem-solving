/*
 *
 */
package hashtable

func minimumRounds(tasks []int) int {
    countMap := make(map[int]int)
    for _, v := range tasks {
        /*
        if _, ok := countMap[v]; ok {
            countMap[v] += 1
        } else {
            countMap[v] = 1
        }
        */
        countMap[v]++
    }

    rounds := 0
    for _, val := range countMap {
        /*
        if val == 1 {
            return -1
        } else if val == 2 || val == 3{
            count += 1
            continue
        }
        if val % 3 == 0 {
            count += (val/3)
        } else if val % 3 == 1 {
            count += ((val / 3) - 1) + 2
        } else if val % 3 == 2 {
            count += (val / 3) + 1
        }
        */
        if val == 1 {
            return -1
        }
        if val%3 == 0 {
            rounds += val/3
        } else {
            rounds += (val/3) + 1
        }
    }
    return rounds
}
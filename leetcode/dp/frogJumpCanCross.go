/*
 * 403. Frog Jump

 A frog is crossing a river. The river is divided into some number of units, and at each unit, 
 there may or may not exist a stone. The frog can jump on a stone, but it must not jump into the water.

Given a list of stones positions (in units) in sorted ascending order, determine if the frog can cross 
the river by landing on the last stone. Initially, the frog is on the first stone and assumes the first 
jump must be 1 unit.

If the frog's last jump was k units, its next jump must be either k - 1, k, or k + 1 units. 
The frog can only jump in the forward direction.
 */
package dp

func canCross(stones []int) bool {
    return canCrossUsing2DArrayO(stones)
}

func canCrossUsingHashTable(stones []int) bool {
    n := len(stones)
        if n == 0 {
            return true
        }

        stepCount := make(map[int]map[int]struct{}, n)
        stepCount[0] = map[int]struct{}{}
        stepCount[0][1] = struct{}{}
        for i := 1; i < n; i++ {
            stepCount[stones[i]] = map[int]struct{}{}
        }
        for i := 0; i < n - 1; i++ {
            stone := stones[i]
            for step := range stepCount[stone] {
                reach := step + stone
                if reach == stones[n - 1] {
                    return true
                }
                set := stepCount[reach]
                if set != nil {
                    set[step] = struct{}{}
                    if step - 1 > 0 {
                        set[step - 1] = struct{}{}
                    }
                    set[step + 1] = struct{}{}
                }
            }
        }
        return false
}

func canCrossUsing2DArray(stones []int) bool {
    n := len(stones)
    dp := make([][]bool, n)
    for i := 0; i < n; i++ {
        dp[i] = make([]bool, n+1)
    }
    dp[0][1] = true
    for i := 1; i < n; i++ {
        for j := 0; j < i; j++ {
            diff := stones[i] - stones[j]
            if diff < 0 || diff > n || !dp[j][diff] {
                continue
            }
            dp[i][diff] = true;
            if diff - 1 >= 0 {
                dp[i][diff - 1] = true
            }
            if diff + 1 <= n {
                dp[i][diff + 1] = true
            }
            if i == n - 1 {
                return true
            }
        }
    }
    return false
}

// This is little optimized than the above one.
/*
 * 
 1. Tighten the diff - 1 check: Since the frog must jump in the forward direction, a jump of 0 units isn't useful. Changing if diff - 1 >= 0 to if diff - 1 > 0 avoids setting dp[i][0] = true (though j < i already prevents diff == 0 from being used).
2. Early pruning in the inner loop: If you iterate j backwards from i - 1 down to 0, diff increases strictly as j decreases. As soon as diff > i + 1 (or diff > n), you can break out of the inner loop instead of continue, cutting down wasted iterations on sparse stone layouts:
 */
func canCrossUsing2DArrayO(stones []int) bool {
    n := len(stones)
    dp := make([][]bool, n)
    for i := 0; i < n; i++ {
        dp[i] = make([]bool, n+1)
    }
    dp[0][1] = true
    for i := 1; i < n; i++ {
        for j := i - 1; j >= 0; j-- {
            diff := stones[i] - stones[j]
            // Max possible jump at index i is i + 1
            if diff > i + 1 {
                break;
            }
            if !dp[j][diff] {
                continue
            }
            dp[i][diff] = true;
            if diff - 1 >= 0 {
                dp[i][diff - 1] = true
            }
            if diff + 1 <= n {
                dp[i][diff + 1] = true
            }
            if i == n - 1 {
                return true
            }
        }
    }
    return false
}
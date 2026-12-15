package main

import "fmt"

func findFarmland(land [][]int) [][]int {
    m, n := len(land), len(land[0])
    res := [][]int{}

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if land[i][j] == 1 {
                r1, c1 := i, j
                r2, c2 := i, j

                for r2+1 < m && land[r2+1][j] == 1 {
                    r2++
                }

                for c2+1 < n && land[i][c2+1] == 1 {
                    c2++
                }

                for r := r1; r <= r2; r++ {
                    for c := c1; c <= c2; c++ {
                        land[r][c] = 0
                    }
                }

                res = append(res, []int{r1, c1, r2, c2})
            }
        }
    }

    return res
}

func main() {
    land := [][]int{
        {1, 0, 0},
        {0, 1, 1},
        {0, 1, 1},
    }

    fmt.Println(findFarmland(land))
}

package main

import (
	"fmt"
)

func main() {
	var n, m int
	_, err := fmt.Scan(&n, &m)
	if err != nil {
		fmt.Println("Ошибка скинирования: ", err)
		return
	}

	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, m)
	}

	dp[0][0] = 1
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			// Вариант 1: Пришли ходом (2 вниз, 1 вправо).
			// Значит, предыдущая клетка была (i-2, j-1)
			if i >= 2 && j >= 1 {
				dp[i][j] += dp[i-2][j-1]
			}

			// Вариант 2: Пришли ходом (1 вниз, 2 вправо).
			// Значит, предыдущая клетка была (i-1, j-2)
			if i >= 1 && j >= 2 {
				dp[i][j] += dp[i-1][j-2]
			}
		}
	}

	fmt.Println(dp[n-1][m-1])
}

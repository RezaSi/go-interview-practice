package main

import (
	"fmt"
)

func main() {
	// Standard U.S. coin denominations in cents
	denominations := []int{1, 5, 10, 25, 50}

	// Test amounts
	amounts := []int{87, 42, 99, 33, 7}

	for _, amount := range amounts {
		// Find minimum number of coins
		minCoins := MinCoins(amount, denominations)

		// Find coin combination
		coinCombo := CoinCombination(amount, denominations)

		// Print results
		fmt.Printf("Amount: %d cents\n", amount)
		fmt.Printf("Minimum coins needed: %d\n", minCoins)
		fmt.Printf("Coin combination: %v\n", coinCombo)
		fmt.Println("---------------------------")
	}
}

func MinCoins(amount int, denominations []int) int {
        return GreedyCoins(amount, denominations).minCoins
}

func CoinCombination(amount int, denominations []int) map[int]int {
        return GreedyCoins(amount, denominations).coinCombos
}

type GreedyCoinsResult struct {
        coinCombos map[int]int
        minCoins   int
}

func GreedyCoins(amount int, denominations []int) GreedyCoinsResult {
        var c int
        combos := make(map[int]int)
        remaining := amount
        for i := len(denominations) - 1; i >= 0; i-- {
                d := denominations[i]
                done := false
                for !done {
                        if d > remaining {
                                done = true
                        } else {
                                remaining -= d
                                combos[d]++
                                c++
                        }
                }
        }
        if remaining > 0 {
            empty := make(map[int]int)
            return GreedyCoinsResult{empty, -1}
        }
        return GreedyCoinsResult{combos, c}
}

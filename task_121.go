package main

func maxProfit(prices []int) int {
	lowestPriceIdenx := 0
	i := 0
	bestDiff := -1
	for {
		diff := prices[i] - prices[lowestPriceIdenx]
		if diff > bestDiff {
			bestDiff = diff
		}
		if prices[i] < prices[lowestPriceIdenx] {
			lowestPriceIdenx = i
		}
		i += 1
		if i == len(prices) {
			return bestDiff
		}
	}
}

package main

import "//fmt"

func bar(charIndexes []int, left int, right int, original_len int, replacesLeft int) int {
	if right > len(charIndexes) {
		right = len(charIndexes) - 1
	}

	currentLen := charIndexes[right] - charIndexes[left] + 1
	spaceAtRight := original_len - charIndexes[right] - 1
	useAtRight := min(spaceAtRight, replacesLeft)
	currentLen += useAtRight
	replacesLeft -= useAtRight

	spaceAtLeft := charIndexes[left]
	useAtLeft := min(spaceAtLeft, replacesLeft)
	currentLen += useAtLeft
	replacesLeft -= useAtLeft

	return currentLen
}

func foo(charIndexes []int, replaces int, original_len int) int {
	maxLen := 1
	// currentLen := 1
	left := 0
	right := 1
	replacesLeft := replaces
	for right < len(charIndexes) {
		toReplace := charIndexes[right] - charIndexes[right-1] - 1
		//fmt.Printf("toReplace %v replacesLeft %v\n", toReplace, replacesLeft)
		replacesLeft -= toReplace
		maxCurrent := bar(charIndexes, left, right-1, original_len, replacesLeft+toReplace)
		//fmt.Printf("maxCurrent %v\n", maxCurrent)
		if maxCurrent > maxLen {
			maxLen = maxCurrent
		}
		if replacesLeft < 0 {

			for replacesLeft < 0 {
				replacesLeft += charIndexes[left+1] - charIndexes[left] - 1
				left += 1
			}
		}

		//fmt.Printf("left %v right %v replacesLeft %v currentLen %v\n", left, right, replacesLeft, currentLen)
		right += 1
	}

	maxCurrent := bar(charIndexes, left, right-1, original_len, replacesLeft)
	if maxCurrent > maxLen {
		maxLen = maxCurrent
	}
	return maxLen
}

func characterReplacement(s string, k int) int {
	charToIndex := make(map[rune][]int, 0)
	for i, c := range s {
		charToIndex[c] = append(charToIndex[c], i)
	}

	maxLen := 0
	for _, charIndexes := range charToIndex {
		//fmt.Printf("\n\nChecking %c: %v %v replaces\n", _, charIndexes, k)
		l := foo(charIndexes, k, len(s))
		if l > maxLen {
			maxLen = l
		}
	}

	return maxLen
}

func main() {
	str := "ABAB"
	n := 2
	//fmt.Printf("%v %v\n", str, n)
	//fmt.Printf("%v\n", characterReplacement(str, n))
}

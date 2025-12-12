package main

import "fmt"

func minWindow(s string, t string) string {
	charsInWindowCount := make(map[byte]int, 0)

	charsToFind := make(map[byte]int, 0)
	for _, c := range t {
		charsInWindowCount[byte(c)] = 0
		charsToFind[byte(c)] += 1
	}

	left := 0
	right := -1

	shortest := ""

	for right < len(s)-1 {
		right += 1
		count, toFind := charsInWindowCount[s[right]]

		if !toFind {
			continue
		}

		charsInWindowCount[s[right]] = count + 1
		neededNumber := charsToFind[s[left]]

		for left < right {
			count, toFind = charsInWindowCount[s[left]]

			if !toFind {
				left += 1
				continue
			}

			if count == neededNumber {
				break
			}

			charsInWindowCount[s[left]] = count - 1
			left += 1
		}

		allInWindow := true

		for key, expected := range charsToFind {
			if charsInWindowCount[key] < expected {
				allInWindow = false
				break
			}
		}

		if allInWindow {
			if len(shortest) == 0 || len(shortest) > right-left+1 {
				shortest = s[left : right+1]
			}
		}
	}
	fmt.Printf("%d, %d\n", left, right)
	return shortest
}

func main() {
	s := "aaflslflsldkalskaaa"
	t := "aaa"
	fmt.Printf("res='%s'\n", minWindow(s, t))
}

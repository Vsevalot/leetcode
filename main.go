package main

import (
	"fmt"
)

// f a s d f f e r t

//         ^ ^

func lengthOfLongestSubstring(s string) int {
    max_length := 0
    start := 0
    charPositions := make(map[rune]int, len(s))

    for i, c := range s {
        pos, exists := charPositions[c]

        if !exists || pos < start {
            charPositions[c] = i
            continue
        }

        max_length = max(max_length, i - start)

        start = pos + 1
        charPositions[c] = i
    }
    return max(max_length, len(s) - start)
}


func main() {
    msg := "aaaaaaaaaaa shenshina!"
    fmt.Println(fmt.Sprintf("%s - %d", msg, lengthOfLongestSubstring(msg)))
}


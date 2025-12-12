package main

// "abcabcbb"
// "bbbbb"
// "pwwkew"
// "aab"
// "abb"

func lengthOfLongestSubstring1(s string) int {
	seenChars := make(map[rune]int, 0)

	longestSubstringLen1 := 0
	substringStart := 0

	for i, c := range s {
		index, exists := seenChars[c]
		if exists && index >= substringStart {
			currentSubstringLen := i - substringStart
			if currentSubstringLen > longestSubstringLen1 {
				longestSubstringLen1 = currentSubstringLen
			}
			substringStart = index + 1
		}
		seenChars[c] = i
	}

	lastSubstringLen := len(s) - substringStart
	if lastSubstringLen > longestSubstringLen1 {
		longestSubstringLen1 = lastSubstringLen
	}

	return longestSubstringLen1
}

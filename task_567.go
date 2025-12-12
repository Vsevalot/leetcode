package main

import "fmt"

type Lukoshko struct {
	charCout    [26]int
	Len         int
	stringChars map[rune]bool
}

func (gs *Lukoshko) Init(s string) {
	gs.stringChars = map[rune]bool{}
	for _, c := range s {
		gs.AddChar(c)
		gs.stringChars[c] = true
	}
}

func (gs *Lukoshko) AddChar(c rune) {
	_, exists := gs.stringChars[c]
	if !exists {
		return
	}
	gs.charCout[c-'a']++
	if gs.charCout[c-'a'] > 0 {
		gs.Len++
	}
}

func (gs *Lukoshko) RemoveChar(c rune) {
	_, exists := gs.stringChars[c]
	if !exists {
		return
	}

	gs.charCout[c-'a']--
	if gs.charCout[c-'a'] >= 0 {
		gs.Len--
	}
}

func checkInclusion(s1 string, s2 string) bool {
	gs := Lukoshko{}
	gs.Init(s1)

	left, right := 0, 0
	for right < len(s2) {
		gs.RemoveChar(rune(s2[right]))
		right += 1

		if right-left > len(s1) {
			gs.AddChar(rune(s2[left]))
			left += 1
		}
		if gs.Len == 0 {
			fmt.Printf("r=%v l=%v\n", right, left)
			fmt.Printf("%v\n", gs)
			return true
		}
	}
	return false
}

func main() {
	s1 := "ab"
	s2 := "eidboaoo"
	fmt.Printf("%v\n", checkInclusion(s1, s2))

}

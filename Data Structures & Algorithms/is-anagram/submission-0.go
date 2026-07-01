import (
	"slices"
)
func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
 	runess := []rune(s)
	runest := []rune(t)
	slices.Sort(runess)
	slices.Sort(runest)
	return string(runess) == string(runest)
}

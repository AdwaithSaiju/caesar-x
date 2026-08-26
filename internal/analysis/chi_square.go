package analysis

import "math"

func ChiSquare(text []byte) float64 {
	counts := CountLetters(text)
	total := LetterCount(text)

	if total == 0 {
		return math.MaxFloat64
	}

	score := 0.0
	for letter, expected := range EnglishFrequency {
		observed := float64(counts[letter])
		expectedCount := expected / 100 * float64(total)
		diff := observed - expectedCount
		score += (diff * diff) / expectedCount
	}
	return score
}

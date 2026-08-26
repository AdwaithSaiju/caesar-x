package analysis

const unknownQuadramPenalty = -10.0

func normalize(text []byte) []byte {
	out := make([]byte, 0, len(text))
	for _, b := range text {
		if b >= 'a' && b <= 'z' {
			out = append(out, b-32)
		} else if b >= 'A' && b <= 'Z' {
			out = append(out, b)
		}
	}
	return out
}

func QuadgramScore(text []byte) float64 {
	clean := normalize(text)
	if len(clean) < 4 {
		return 0
	}

	score := 0.0
	for i := 0; i <= len(clean)-4; i++ {
		gram := string(clean[i : i+4])
		if s, ok := quadgramScores[gram]; ok {
			score += s
		} else {
			score += unknownQuadramPenalty
		}
	}
	return score
}

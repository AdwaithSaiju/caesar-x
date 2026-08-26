package crack

import (
	"sort"

	"github.com/AdwaithSaiju/caesar-x/internal/analysis"
	"github.com/AdwaithSaiju/caesar-x/internal/cipher"
)

type Candidate struct {
	Key        int
	Plaintext  string
	ChiScore   float64
	QuadScore  float64
	FinalScore float64
}

func BruteForce(ciphertext []byte) []Candidate {
	candidates := make([]Candidate, 0, 26)

	for key := 0; key < 26; key++ {
		plaintext := cipher.Decrypt(ciphertext, key)
		chi := analysis.ChiSquare(plaintext)
		quad := analysis.QuadgramScore(plaintext)

		candidates = append(candidates, Candidate{
			Key:        key,
			Plaintext:  string(plaintext),
			ChiScore:   chi,
			QuadScore:  quad,
			FinalScore: quad - chi*0.05,
		})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].FinalScore > candidates[j].FinalScore
	})

	return candidates
}

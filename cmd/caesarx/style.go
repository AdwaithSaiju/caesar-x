package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"golang.org/x/term"
)

var useColor bool
var boxW int

func init() {
	if os.Getenv("NO_COLOR") != "" {
		useColor = false
		return
	}
	if runtime.GOOS == "windows" {
		useColor = os.Getenv("ANSICON") != "" || os.Getenv("WT_SESSION") != ""
	} else {
		useColor = true
	}

	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w < 40 {
		boxW = 60
	} else {
		boxW = w - 4
	}
}

func c(code, s string) string {
	if !useColor {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func bold(s string) string      { return c("1", s) }
func dimStr(s string) string    { return c("2", s) }
func cyanStr(s string) string   { return c("36", s) }
func greenStr(s string) string  { return c("32", s) }
func yellowStr(s string) string { return c("33", s) }
func redStr(s string) string    { return c("31", s) }

func boxTop() {
	fmt.Printf("  %s%s%s\n", cyanStr("┌"), strings.Repeat("─", boxW), cyanStr("┐"))
}

func boxBot() {
	fmt.Printf("  %s%s%s\n", cyanStr("└"), strings.Repeat("─", boxW), cyanStr("┘"))
}

func boxMid() {
	fmt.Printf("  %s%s%s\n", cyanStr("├"), strings.Repeat("─", boxW), cyanStr("┤"))
}

func boxLine(content string) {
	visLen := len(stripAnsi(content))
	if visLen > boxW {
		maxContent := boxW - 3
		content = content[:maxContent] + "..."
		visLen = boxW
	}
	padding := boxW - visLen
	fmt.Printf("  %s%s%s%s\n", cyanStr("│"), content, strings.Repeat(" ", padding), cyanStr("│"))
}

func boxLine2(left, right string) {
	used := len(stripAnsi(left)) + len(stripAnsi(right)) + 1
	padding := boxW - used
	if padding < 0 {
		padding = 0
	}
	fmt.Printf("  %s%s %s%s%s\n", cyanStr("│"), left, right, strings.Repeat(" ", padding), cyanStr("│"))
}

func boxCenter(s string) {
	padding := (boxW - len(stripAnsi(s))) / 2
	right := boxW - padding - len(stripAnsi(s))
	if padding < 0 {
		padding = 0
	}
	if right < 0 {
		right = 0
	}
	fmt.Printf("  %s%s%s%s%s\n", cyanStr("│"), strings.Repeat(" ", padding), s, strings.Repeat(" ", right), cyanStr("│"))
}

func stripAnsi(s string) string {
	out := make([]byte, 0, len(s))
	inEscape := false
	for i := 0; i < len(s); i++ {
		if i < len(s)-1 && s[i] == '\033' && s[i+1] == '[' {
			inEscape = true
			continue
		}
		if inEscape {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEscape = false
			}
			continue
		}
		out = append(out, s[i])
	}
	return string(out)
}

// Result holds one candidate from the cracker.
type Result struct {
	Key        int
	QuadScore  float64
	ChiSquare  float64
	FinalScore float64
	Plaintext  string
}

// ShowCrackReport renders the full cryptanalysis output.
func ShowCrackReport(cipher string, results []Result) {
	if len(results) == 0 {
		boxTop()
		boxCenter(redStr("No candidates produced."))
		boxBot()
		return
	}

	winner := results[0]

	boxTop()
	boxCenter(bold(cyanStr("CAESAR-X Cryptanalysis Report")))
	boxBot()

	boxTop()
	boxLine2(dimStr("  Cipher:"), yellowStr("Caesar"))
	cipherDisplay := cipher
	if len(cipherDisplay) > boxW-20 {
		cipherDisplay = cipherDisplay[:boxW-23] + "..."
	}
	boxLine2(dimStr("  Ciphertext:"), cipherDisplay)
	boxBot()

	boxTop()
	boxCenter(bold(greenStr("─── Top Candidate ──────────────────────────────")))
	boxLine("")
	boxLine2(dimStr("  Key:"), bold(fmt.Sprintf("%2d", winner.Key)))
	boxLine2(dimStr("  Quad Score:"), fmt.Sprintf("%.2f", winner.QuadScore))
	boxLine2(dimStr("  Chi-Square:"), fmt.Sprintf("%.2f", winner.ChiSquare))
	boxLine2(dimStr("  Final Score:"), bold(fmt.Sprintf("%.2f", winner.FinalScore)))
	boxLine("")

	wrapped := wrapPlaintext(winner.Plaintext, boxW-4)
	for _, line := range wrapped {
		boxLine("  " + line)
	}

	if len(results) > 1 {
		gap := winner.FinalScore - results[1].FinalScore
		boxLine("")
		boxLine2(dimStr("  Score gap (vs #2):"), greenStr(fmt.Sprintf("%.2f", gap)))
	}
	boxBot()

	if len(results) > 1 {
		boxTop()
		boxCenter(bold(cyanStr("─── Ranking ────────────────────────────────────")))
		boxLine("")

		limit := 10
		if len(results) < limit {
			limit = len(results)
		}

		for i := 1; i < limit; i++ {
			r := results[i]
			num := fmt.Sprintf("%2d.", i+1)
			keyStr := fmt.Sprintf("Key: %2d", r.Key)
			scoreStr := fmt.Sprintf("Score: %.2f", r.FinalScore)

			summary := fmt.Sprintf("%s %s | %s | ", dimStr(num), keyStr, scoreStr)

			snippet := r.Plaintext
			maxSnippet := boxW - len(stripAnsi(summary)) - 4
			if maxSnippet < 10 {
				maxSnippet = 10
			}
			if len(snippet) > maxSnippet {
				snippet = snippet[:maxSnippet-3] + "..."
			}

			boxLine("  " + summary + dimStr(snippet))
		}
		boxBot()
	}
}

func wrapPlaintext(text string, width int) []string {
	if width < 10 {
		width = 10
	}
	var lines []string
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{text}
	}

	current := words[0]
	for _, w := range words[1:] {
		if len(current)+1+len(w) <= width {
			current += " " + w
		} else {
			lines = append(lines, current)
			current = w
		}
	}
	lines = append(lines, current)
	return lines
}

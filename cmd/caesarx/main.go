package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/AdwaithSaiju/caesar-x/internal/cipher"
	"github.com/AdwaithSaiju/caesar-x/internal/crack"
)

const version = "0.3.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "encrypt":
		cmdEncrypt()
	case "decrypt":
		cmdDecrypt()
	case "crack":
		cmdCrack()
	case "version":
		fmt.Println()
		boxTop()
		boxCenter(bold(cyanStr("CAESAR-X")))
		boxCenter(dimStr("v" + version))
		boxBot()
		fmt.Println()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "\n  error: unknown command '%s'\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func cmdEncrypt() {
	key, text, raw, err := parseKeyText(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	result := cipher.EncryptString(text, key)
	if raw {
		fmt.Println(result)
		return
	}
	fmt.Println()
	boxTop()
	boxCenter(bold(cyanStr("CAESAR-X")))
	boxMid()
	boxLine2("  mode     ", bold("encrypt"))
	boxLine2("  key      ", yellowStr(fmt.Sprintf("%d", key)))
	boxMid()
	boxLine2("  input    ", fitText(text, boxW-14))
	boxLine2("  output   ", greenStr(bold(fitText(result, boxW-14))))
	boxBot()
	fmt.Println()
}

func cmdDecrypt() {
	key, text, raw, err := parseKeyText(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	result := cipher.DecryptString(text, key)
	if raw {
		fmt.Println(result)
		return
	}
	fmt.Println()
	boxTop()
	boxCenter(bold(cyanStr("CAESAR-X")))
	boxMid()
	boxLine2("  mode     ", bold("decrypt"))
	boxLine2("  key      ", yellowStr(fmt.Sprintf("%d", key)))
	boxMid()
	boxLine2("  input    ", fitText(text, boxW-14))
	boxLine2("  output   ", greenStr(bold(fitText(result, boxW-14))))
	boxBot()
	fmt.Println()
}

func cmdCrack() {
	var text string
	var readFile bool

	for i := 2; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "-f", "--file":
			if i+1 >= len(os.Args) {
				fmt.Fprintf(os.Stderr, "error: -f requires a filename\n")
				os.Exit(1)
			}
			data, err := os.ReadFile(os.Args[i+1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
				os.Exit(1)
			}
			text = strings.TrimSpace(string(data))
			readFile = true
			i++
		default:
			if !readFile {
				text = os.Args[i]
			}
		}
	}

	if text == "" {
		fmt.Fprintf(os.Stderr, "error: no ciphertext provided\n")
		os.Exit(1)
	}

	ciphertext := []byte(text)
	candidates := crack.BruteForce(ciphertext)
	best := candidates[0]

	printReport(ciphertext, candidates, best)
}

func printReport(ciphertext []byte, candidates []crack.Candidate, best crack.Candidate) {
	gap := 0.0
	if len(candidates) >= 2 {
		gap = best.FinalScore - candidates[1].FinalScore
	}

	fmt.Println()

	// header box
	boxTop()
	boxCenter(bold(cyanStr("CAESAR-X  v0.3.0")))
	boxCenter(dimStr("Caesar Cipher Cryptanalysis"))
	boxMid()
	boxLine2("  cipher     ", bold("caesar"))
	boxLine2("  keys       ", fmt.Sprintf("%d tested", len(candidates)))
	boxLine("")
	boxLine("  " + dimStr("ciphertext:"))
	for _, line := range wrapPlaintext(string(ciphertext), boxW-4) {
		boxLine("  " + yellowStr(line))
	}
	boxBot()

	fmt.Println()

	// decrypted box
	boxTop()
	boxCenter(bold(greenStr("DECRYPTED")))
	boxMid()
	boxLine2("  key         ", yellowStr(bold(fmt.Sprintf("%d", best.Key))))
	boxLine2("  score       ", fmt.Sprintf("%.2f", best.FinalScore))
	boxLine2("  chi-square  ", fmt.Sprintf("%.2f", best.ChiScore))
	boxLine2("  quad-grams  ", fmt.Sprintf("%.2f", best.QuadScore))

	gapStr := fmt.Sprintf("%.2f", gap)
	if gap > 20 {
		boxLine2("  confidence  ", greenStr(gapStr+"  HIGH"))
	} else if gap > 5 {
		boxLine2("  confidence  ", yellowStr(gapStr+"  MEDIUM"))
	} else {
		boxLine2("  confidence  ", redStr(gapStr+"  LOW"))
	}
	boxLine("")
	boxLine("  " + dimStr("plaintext:"))
	for _, line := range wrapPlaintext(best.Plaintext, boxW-4) {
		boxLine("  " + greenStr(bold(line)))
	}
	boxBot()

	fmt.Println()

	// ranking box
	boxTop()
	boxCenter(bold(cyanStr("ALL KEYS RANKED")))
	boxMid()

	for i, c := range candidates {
		var tag string
		if i == 0 {
			tag = greenStr(bold(" *"))
		} else {
			tag = dimStr("  ")
		}

		rank := fmt.Sprintf("#%02d", i+1)
		key := fmt.Sprintf("key=%02d", c.Key)
		score := fmt.Sprintf("%8.2f", c.FinalScore)

		prefix := fmt.Sprintf("%s %s  %s  %s  ", tag, dimStr(rank), key, score)
		avail := boxW - len(stripAnsi(prefix)) - 2
		if avail < 10 {
			avail = 10
		}

		var line string
		if i == 0 {
			line = prefix + greenStr(bold(fitText(c.Plaintext, avail)))
		} else {
			line = prefix + dimStr(fitText(c.Plaintext, avail))
		}

		boxLine("  " + line)

		if i < len(candidates)-1 {
			fmt.Printf("  %s%s%s\n", cyanStr("│"), dimStr(strings.Repeat(" ", boxW)), cyanStr("│"))
		}
	}
	boxBot()
	fmt.Println()
}

func printUsage() {
	fmt.Println()
	boxTop()
	boxCenter(bold(cyanStr("CAESAR-X  v" + version)))
	boxCenter(dimStr("Caesar Cipher Cryptanalysis"))
	boxMid()
	boxLine("  usage:")
	boxLine("")
	boxLine("    encrypt --key <N> <text>    Encrypt text")
	boxLine("    decrypt --key <N> <text>    Decrypt text")
	boxLine("    crack <ciphertext>          Auto-crack")
	boxLine("    crack -f <file>             Crack from file")
	boxLine("    version                     Print version")
	boxLine("    help                        This message")
	boxBot()
	fmt.Println()
}

// fitText truncates s to max visible chars, adding "..." if needed.
func fitText(s string, max int) string {
	if max < 10 {
		max = 10
	}
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}

func parseKeyText(args []string) (int, string, bool, error) {
	var key int
	var text string
	var raw bool

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-k", "--key":
			if i+1 >= len(args) {
				return 0, "", false, fmt.Errorf("--key requires a number")
			}
			k, err := strconv.Atoi(args[i+1])
			if err != nil {
				return 0, "", false, fmt.Errorf("invalid key: %s", args[i+1])
			}
			key = k
			i++
		case "-r", "--raw":
			raw = true
		default:
			if text == "" {
				text = args[i]
			}
		}
	}

	if text == "" {
		return 0, "", false, fmt.Errorf("no text provided")
	}
	return key, text, raw, nil
}

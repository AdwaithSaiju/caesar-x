# CAESAR-X

A command-line tool that cracks Caesar ciphers automatically using frequency analysis. No key needed — it tries all 26 shifts and scores each one against English language statistics to find the correct decryption.

## How it works

The cracker works by brute-forcing all 26 possible shifts and scoring each result with two independent metrics:

1. **Chi-square test** — compares letter frequencies in the decrypted text against known English letter frequencies. Lower score = closer to English.

2. **Quadgram scoring** — breaks the text into 4-letter chunks (quadrams) and looks up log10 probability scores from a precomputed dataset of 500 English quadrams. Higher score = more likely English. Unknown quadrams get a penalty of -10.

The final score is combined as:

```
FinalScore = QuadgramScore - (ChiSquare × 0.05)
```

The candidate with the highest final score wins. The gap between the top candidate and the runner-up is used as a confidence indicator.

## Install

```
go install github.com/AdwaithSaiju/caesar-x/cmd/caesarx@latest
```

Or clone and build locally:

```
git clone https://github.com/AdwaithSaiju/caesar-x.git
cd caesar-x
go build -o caesarx ./cmd/caesarx/
```

Requires Go 1.27+.

## Usage

### Encrypt

```
caesarx encrypt --key 7 "HELLO WORLD"
```

Output:

```
  ┌──────────────────────────────────────────────────────┐
  │                       CAESAR-X                       │
  ├──────────────────────────────────────────────────────┤
  │  mode      encrypt                                   │
  │  key       7                                         │
  ├──────────────────────────────────────────────────────┤
  │  input     HELLO WORLD                               │
  │  output    OLSSV DVYSK                               │
  └──────────────────────────────────────────────────────┘
```

For piping, use `--raw` / `-r` to get plain text output with no decoration:

```
caesarx encrypt -r --key 7 "HELLO WORLD" | caesarx decrypt -r --key 7
```

### Decrypt

```
caesarx decrypt --key 7 "OLSSV DVYSK"
```

### Crack (automatic)

```
caesarx crack "KHOOR ZRUOG"
```

From a file:

```
caesarx crack -f ciphertext.txt
```

Output shows the top candidate, score breakdown, confidence level, and a ranked list of all 26 candidates.

### Version

```
caesarx version
```

## Project structure

```
caesar-x/
├── cmd/caesarx/
│   ├── main.go          # CLI entry point, command handlers
│   └── style.go         # terminal UI — boxes, colors, layout
├── internal/
│   ├── analysis/
│   │   ├── frequency.go      # English letter frequency table
│   │   ├── chi_square.go     # chi-square scoring function
│   │   ├── quadgram.go       # quadram scoring logic
│   │   └── quadgram_data.go  # 500-entry quadram log10 probability table
│   ├── cipher/
│   │   └── caesar.go    # encrypt/decrypt with 256-byte lookup table
│   └── crack/
│       └── brute.go     # brute-force all 26 keys, sort by score
├── data/
│   └── english_quadgrams.json  # reference quadram data (not used at runtime)
├── go.mod
└── go.sum
```

## Scoring details

### Chi-square

Standard chi-square goodness-of-fit test. Counts letter frequencies in the decrypted text, compares them against the expected English frequency distribution. The formula:

```
χ² = Σ (observed - expected)² / expected
```

### Quadgram scoring

Each 4-letter window in the text is looked up in a precomputed map of log10 probabilities. The values come from a corpus of English text. The sum of all quadram log-probabilities gives the total score.

Unknown quadrams (not in the table) receive a flat penalty of -10.0 to avoid rewarding gibberish that happens to match letter frequencies.

### Confidence

The confidence level is the score gap between the first and second candidates:

| Gap     | Rating  |
|---------|---------|
| > 20    | HIGH    |
| > 5     | MEDIUM  |
| ≤ 5     | LOW     |

## License

MIT

package cipher

func Encrypt(data []byte, shift int) []byte {
	shift = normShift(shift)
	table := buildTable(shift)
	dst := make([]byte, len(data))
	for i, b := range data {
		dst[i] = table[b]
	}
	return dst
}

func Decrypt(src []byte, shift int) []byte {
	return Encrypt(src, -shift)
}

func EncryptString(text string, shift int) string {
	return string(Encrypt([]byte(text), shift))
}

func DecryptString(text string, shift int) string {
	return string(Decrypt([]byte(text), shift))
}

func buildTable(shift int) [256]byte {
	var table [256]byte
	for i := 0; i < 256; i++ {
		table[i] = byte(i)
	}
	for i := 'A'; i <= 'Z'; i++ {
		table[i] = byte('A' + (i-'A'+rune(shift))%26)
	}
	for i := 'a'; i <= 'z'; i++ {
		table[i] = byte('a' + (i-'a'+rune(shift))%26)
	}
	return table
}

func normShift(shift int) int {
	shift %= 26
	if shift < 0 {
		shift += 26
	}
	return shift
}

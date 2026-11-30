package cipher

import (
	"fmt"
	"strings"
)

// EncryptVigenere encrypts letters with the Vigenere cipher. Text is
// uppercased, French accents are removed, and non-letters are copied without
// consuming a key character.
func EncryptVigenere(message, key string) (string, error) {
	return transformVigenere(message, key, false)
}

// DecryptVigenere decrypts letters with the Vigenere cipher. Text is
// uppercased, French accents are removed, and non-letters are copied without
// consuming a key character.
func DecryptVigenere(message, key string) (string, error) {
	return transformVigenere(message, key, true)
}

func transformVigenere(message, key string, decrypt bool) (string, error) {
	key = lettersOnly(normalizeVigenereText(key))
	if key == "" {
		return "", fmt.Errorf("key must contain at least one letter A-Z")
	}

	normalized := normalizeVigenereText(message)
	var result strings.Builder
	result.Grow(len(normalized))
	keyPosition := 0
	for i := 0; i < len(normalized); i++ {
		char := normalized[i]
		if char < 'A' || char > 'Z' {
			result.WriteByte(char)
			continue
		}

		shift := int(key[keyPosition%len(key)] - 'A')
		if decrypt {
			shift = -shift
		}
		result.WriteByte(byte((int(char-'A')+shift+26)%26) + 'A')
		keyPosition++
	}
	return result.String(), nil
}

// BreakVigenere estimates a Vigenere key of known length by treating the most
// frequent letter in each column as E, as specified in TP2.
func BreakVigenere(ciphertext string, keyLength int) (string, error) {
	if keyLength <= 0 {
		return "", fmt.Errorf("key length must be greater than zero")
	}
	letters := []byte(lettersOnly(normalizeVigenereText(ciphertext)))
	if len(letters) < keyLength {
		return "", fmt.Errorf("ciphertext must contain at least %d letters", keyLength)
	}

	key := make([]byte, keyLength)
	for column := 0; column < keyLength; column++ {
		var frequencies [26]int
		for i := column; i < len(letters); i += keyLength {
			frequencies[letters[i]-'A']++
		}
		mostFrequent := 0
		for letter := 1; letter < len(frequencies); letter++ {
			if frequencies[letter] > frequencies[mostFrequent] {
				mostFrequent = letter
			}
		}
		key[column] = byte((mostFrequent-('E'-'A')+26)%26) + 'A'
	}
	return string(key), nil
}

func lettersOnly(text string) string {
	var letters strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] >= 'A' && text[i] <= 'Z' {
			letters.WriteByte(text[i])
		}
	}
	return letters.String()
}

func normalizeVigenereText(text string) string {
	var normalized strings.Builder
	normalized.Grow(len(text))
	for _, char := range text {
		upper := strings.ToUpper(string(char))
		switch upper {
		case "À", "Á", "Â", "Ã", "Ä", "Å":
			normalized.WriteByte('A')
		case "Æ":
			normalized.WriteString("AE")
		case "Ç":
			normalized.WriteByte('C')
		case "È", "É", "Ê", "Ë":
			normalized.WriteByte('E')
		case "Ì", "Í", "Î", "Ï":
			normalized.WriteByte('I')
		case "Ñ":
			normalized.WriteByte('N')
		case "Ò", "Ó", "Ô", "Õ", "Ö":
			normalized.WriteByte('O')
		case "Œ":
			normalized.WriteString("OE")
		case "Ù", "Ú", "Û", "Ü":
			normalized.WriteByte('U')
		case "Ý", "Ÿ":
			normalized.WriteByte('Y')
		default:
			normalized.WriteString(upper)
		}
	}
	return normalized.String()
}

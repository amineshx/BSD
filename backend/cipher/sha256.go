package cipher

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// SHA256Text returns the lowercase hexadecimal SHA-256 digest of a UTF-8 string.
func SHA256Text(text string) string {
	digest := sha256.Sum256([]byte(text))
	return hex.EncodeToString(digest[:])
}

// SHA256Bytes returns the lowercase hexadecimal SHA-256 digest of bytes.
func SHA256Bytes(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

// CompareSHA256 reports whether two byte slices have identical contents.
func CompareSHA256(first, second []byte) (bool, string, string) {
	firstHash := SHA256Bytes(first)
	secondHash := SHA256Bytes(second)
	return firstHash == secondHash, firstHash, secondHash
}

// BruteForceFourLetterPassword searches the fixed uppercase A-Z^4 challenge
// space and returns the word matching the supplied SHA-256 hex digest.
func BruteForceFourLetterPassword(target string) (string, error) {
	expected, err := hex.DecodeString(target)
	if err != nil || len(expected) != sha256.Size {
		return "", fmt.Errorf("sha256 must be a 64-character hexadecimal digest")
	}

	var candidate [4]byte
	for a := byte('A'); a <= 'Z'; a++ {
		candidate[0] = a
		for b := byte('A'); b <= 'Z'; b++ {
			candidate[1] = b
			for c := byte('A'); c <= 'Z'; c++ {
				candidate[2] = c
				for d := byte('A'); d <= 'Z'; d++ {
					candidate[3] = d
					digest := sha256.Sum256(candidate[:])
					match := true
					for i := range digest {
						if digest[i] != expected[i] {
							match = false
							break
						}
					}
					if match {
						return string(candidate[:]), nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("no four-letter uppercase password matches the digest")
}

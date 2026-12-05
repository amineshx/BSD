package cipher

import (
	"fmt"
	"math"
)

const maxToyRSAModulus int64 = 10_000_000

// RSAKey contains the public and private values for a small educational RSA key.
type RSAKey struct {
	P   int64 `json:"p"`
	Q   int64 `json:"q"`
	N   int64 `json:"n"`
	Phi int64 `json:"phi"`
	E   int64 `json:"e"`
	D   int64 `json:"d"`
}

// GenerateToyRSAKey computes n, phi(n), and the smallest positive d satisfying
// (e*d) mod phi(n) == 1. This intentionally uses small trial-division and
// sequential-search algorithms for the TP; it is not production RSA.
func GenerateToyRSAKey(p, q, e int64) (RSAKey, error) {
	if !isPrime(p) || !isPrime(q) {
		return RSAKey{}, fmt.Errorf("p and q must be prime numbers")
	}
	if p == q {
		return RSAKey{}, fmt.Errorf("p and q must be distinct primes")
	}
	if p > maxToyRSAModulus/q {
		return RSAKey{}, fmt.Errorf("n must not exceed %d for the toy RSA module", maxToyRSAModulus)
	}
	n := p * q
	if n <= 25 {
		return RSAKey{}, fmt.Errorf("n must be greater than 25 to encode A-Z")
	}
	phi := (p - 1) * (q - 1)
	if e < 2 || e >= phi {
		return RSAKey{}, fmt.Errorf("e must be between 2 and phi(n)-1")
	}
	if greatestCommonDivisor(e, phi) != 1 {
		return RSAKey{}, fmt.Errorf("e and phi(n) must be coprime")
	}

	for d := int64(1); d < phi; d++ {
		if multiplyModulo(e, d, phi) == 1 {
			return RSAKey{P: p, Q: q, N: n, Phi: phi, E: e, D: d}, nil
		}
	}
	return RSAKey{}, fmt.Errorf("no private exponent found")
}

// EncryptRSA encrypts an uppercase A-Z message, mapping A to 0 through Z to 25.
func EncryptRSA(message string, n, e int64) ([]int64, error) {
	if err := validateRSAParameters(n, e); err != nil {
		return nil, err
	}
	if err := validateMessage(message); err != nil {
		return nil, err
	}
	ciphertext := make([]int64, len(message))
	for i := range message {
		ciphertext[i] = modularPower(int64(message[i]-'A'), e, n)
	}
	return ciphertext, nil
}

// DecryptRSA decrypts numeric RSA blocks and maps values 0 through 25 to A-Z.
func DecryptRSA(ciphertext []int64, n, d int64) (string, error) {
	if err := validateRSAParameters(n, d); err != nil {
		return "", err
	}
	plaintext := make([]byte, len(ciphertext))
	for i, block := range ciphertext {
		if block < 0 || block >= n {
			return "", fmt.Errorf("ciphertext block at index %d must be in [0, n)", i)
		}
		value := modularPower(block, d, n)
		if value > 25 {
			return "", fmt.Errorf("decrypted value at index %d is %d, outside A-Z range 0-25", i, value)
		}
		plaintext[i] = byte(value) + 'A'
	}
	return string(plaintext), nil
}

// CrackToyRSA factors n by trial division and derives the private exponent.
func CrackToyRSA(n, e int64) (RSAKey, error) {
	if n <= 25 || n > maxToyRSAModulus {
		return RSAKey{}, fmt.Errorf("n must be greater than 25 and no greater than %d", maxToyRSAModulus)
	}
	for p := int64(2); p <= n/p; p++ {
		if n%p != 0 {
			continue
		}
		q := n / p
		if !isPrime(p) || !isPrime(q) {
			return RSAKey{}, fmt.Errorf("n must be the product of two distinct primes")
		}
		return GenerateToyRSAKey(p, q, e)
	}
	return RSAKey{}, fmt.Errorf("n must be the product of two distinct primes")
}

func modularPower(base, exponent, modulus int64) int64 {
	result := int64(1 % modulus)
	base %= modulus
	for i := int64(0); i < exponent; i++ {
		result = multiplyModulo(result, base, modulus)
	}
	return result
}

func multiplyModulo(a, b, modulus int64) int64 {
	result := int64(0)
	a %= modulus
	for b > 0 {
		if b&1 == 1 {
			result = addModulo(result, a, modulus)
		}
		b >>= 1
		if b > 0 {
			a = addModulo(a, a, modulus)
		}
	}
	return result
}

func addModulo(a, b, modulus int64) int64 {
	if a >= modulus-b {
		return a - (modulus - b)
	}
	return a + b
}

func validateRSAParameters(n, exponent int64) error {
	if n <= 25 || n > maxToyRSAModulus {
		return fmt.Errorf("n must be greater than 25 and no greater than %d", maxToyRSAModulus)
	}
	if exponent < 1 || exponent > maxToyRSAModulus {
		return fmt.Errorf("exponent must be between 1 and %d", maxToyRSAModulus)
	}
	return nil
}

func greatestCommonDivisor(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func isPrime(value int64) bool {
	if value < 2 {
		return false
	}
	if value%2 == 0 {
		return value == 2
	}
	limit := int64(math.Sqrt(float64(value)))
	for divisor := int64(3); divisor <= limit; divisor += 2 {
		if value%divisor == 0 {
			return false
		}
	}
	return true
}

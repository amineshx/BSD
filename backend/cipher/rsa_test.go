package cipher

import (
	"reflect"
	"testing"
)

func TestGenerateToyRSAKeyExamples(t *testing.T) {
	key, err := GenerateToyRSAKey(5, 11, 3)
	if err != nil {
		t.Fatal(err)
	}
	if key.N != 55 || key.Phi != 40 || key.D != 27 {
		t.Fatalf("key = %+v, want n=55 phi=40 d=27", key)
	}

	key, err = GenerateToyRSAKey(61, 53, 17)
	if err != nil {
		t.Fatal(err)
	}
	if key.N != 3233 || key.D != 2753 {
		t.Fatalf("key = %+v, want n=3233 d=2753", key)
	}
}

func TestRSAEncryptDecryptExamples(t *testing.T) {
	if got := modularPower(9, 3, 55); got != 14 {
		t.Fatalf("modularPower(9, 3, 55) = %d, want 14", got)
	}
	if got := modularPower(14, 27, 55); got != 9 {
		t.Fatalf("modularPower(14, 27, 55) = %d, want 9", got)
	}
	blocks, err := EncryptRSA("BSD", 55, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(blocks, []int64{1, 2, 27}) {
		t.Fatalf("EncryptRSA(BSD) = %v, want [1 2 27]", blocks)
	}
	plaintext, err := DecryptRSA(blocks, 55, 27)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "BSD" {
		t.Fatalf("DecryptRSA() = %q, want BSD", plaintext)
	}
	if got := modularPower(65, 17, 3233); got != 2790 {
		t.Fatalf("modularPower(65, 17, 3233) = %d, want 2790", got)
	}
}

func TestCrackToyRSA(t *testing.T) {
	key, err := CrackToyRSA(6887, 19)
	if err != nil {
		t.Fatal(err)
	}
	if key.P*key.Q != 6887 || key.Phi != (key.P-1)*(key.Q-1) || (key.E*key.D)%key.Phi != 1 {
		t.Fatalf("invalid recovered key: %+v", key)
	}
	plaintext, err := DecryptRSA([]int64{761, 1084, 1084, 876, 6714, 5313, 1967, 2031}, key.N, key.D)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "XKKCPWIG" {
		t.Fatalf("cracked challenge plaintext = %q, want XKKCPWIG", plaintext)
	}
}

func TestDecryptTP3PrivateKeyChallenge(t *testing.T) {
	plaintext, err := DecryptRSA([]int64{2597, 1443, 5445, 478, 933, 5382, 2597, 4370}, 8777, 3533)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "MXLOZPMY" {
		t.Fatalf("private-key challenge plaintext = %q, want MXLOZPMY", plaintext)
	}
}

func TestRSARejectsInvalidInputs(t *testing.T) {
	if _, err := GenerateToyRSAKey(4, 11, 3); err == nil {
		t.Fatal("expected composite p to be rejected")
	}
	if _, err := GenerateToyRSAKey(5, 11, 10); err == nil {
		t.Fatal("expected non-coprime e to be rejected")
	}
	if _, err := EncryptRSA("B", 25, 3); err == nil {
		t.Fatal("expected n <= 25 to be rejected")
	}
	if _, err := DecryptRSA([]int64{55}, 55, 27); err == nil {
		t.Fatal("expected ciphertext block >= n to be rejected")
	}
}

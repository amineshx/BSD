package cipher

import "testing"

func TestSHA256TextExamples(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"abc", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		{"", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"BSD", "49d9777da612e1f4e9269fa9f93ea324a66f9dcc7722ad812de124ef3f266d93"},
	}
	for _, tt := range tests {
		if got := SHA256Text(tt.text); got != tt.want {
			t.Errorf("SHA256Text(%q) = %s, want %s", tt.text, got, tt.want)
		}
	}
}

func TestCompareSHA256(t *testing.T) {
	identical, firstHash, secondHash := CompareSHA256([]byte("same"), []byte("same"))
	if !identical || firstHash != secondHash {
		t.Fatalf("equal files: identical=%v hashes=%s/%s", identical, firstHash, secondHash)
	}
	identical, firstHash, secondHash = CompareSHA256([]byte("one"), []byte("two"))
	if identical || firstHash == secondHash {
		t.Fatalf("different files unexpectedly matched: identical=%v", identical)
	}
}

func TestBruteForceFourLetterPassword(t *testing.T) {
	const target = "65ce8432efe23ab9227869daae21058793f70fa7672ce9ebed2b79fcce5fd7e7"
	password, err := BruteForceFourLetterPassword(target)
	if err != nil {
		t.Fatal(err)
	}
	if len(password) != 4 || SHA256Text(password) != target {
		t.Fatalf("password %q does not match target digest", password)
	}
}

func TestBruteForceFourLetterPasswordRejectsInvalidDigest(t *testing.T) {
	if _, err := BruteForceFourLetterPassword("not-a-hash"); err == nil {
		t.Fatal("expected invalid digest to be rejected")
	}
}

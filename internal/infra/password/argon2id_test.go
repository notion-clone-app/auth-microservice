package password

import "testing"

func TestArgon2idHashAndCompare(t *testing.T) {
	hasher := NewArgon2id()
	hash, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	matches, err := hasher.Compare("correct horse battery staple", hash)
	if err != nil || !matches {
		t.Fatalf("expected password to match: matches=%v err=%v", matches, err)
	}

	matches, err = hasher.Compare("wrong password", hash)
	if err != nil || matches {
		t.Fatalf("expected password not to match: matches=%v err=%v", matches, err)
	}
}

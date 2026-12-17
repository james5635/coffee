package utils

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPasswordUsesArgon2id(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q, want an Argon2id hash", hash)
	}
	if strings.Contains(hash, "correct horse") {
		t.Fatalf("hash contains the plaintext password")
	}
	if err := VerifyPassword(hash, "correct horse battery staple"); err != nil {
		t.Errorf("VerifyPassword(correct): %v", err)
	}
	if err := VerifyPassword(hash, "wrong"); err == nil {
		t.Errorf("VerifyPassword(wrong) succeeded, want failure")
	}
	if NeedsRehash(hash) {
		t.Errorf("NeedsRehash(argon2id) = true, want false")
	}
}

func TestVerifyPasswordSupportsLegacyBcrypt(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("legacy-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	if err := VerifyPassword(string(hash), "legacy-password"); err != nil {
		t.Errorf("VerifyPassword: %v", err)
	}
	if err := VerifyPassword(string(hash), "wrong"); err == nil {
		t.Errorf("VerifyPassword(wrong) succeeded, want failure")
	}
	if !NeedsRehash(string(hash)) {
		t.Errorf("NeedsRehash(bcrypt) = false, want true")
	}
}

func TestVerifyPasswordRejectsMalformedHashes(t *testing.T) {
	for _, hash := range []string{"", "not-a-hash", "$argon2id$v=19$bogus"} {
		if err := VerifyPassword(hash, "password"); err == nil {
			t.Errorf("VerifyPassword(%q) succeeded, want failure", hash)
		}
	}
}

func TestHashPasswordIsSalted(t *testing.T) {
	first, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	second, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if first == second {
		t.Errorf("two hashes of the same password are identical; salt is missing")
	}
}

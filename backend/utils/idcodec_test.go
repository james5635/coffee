package utils

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("ID_SECRET", "test-id-secret")
	os.Exit(m.Run())
}

func TestResolveIDSecretRequiresEnv(t *testing.T) {
	if _, err := ResolveIDSecret(func(string) string { return "" }); err == nil {
		t.Fatal("expected an error when ID_SECRET is unset")
	}
	secret, err := ResolveIDSecret(func(string) string { return " configured-secret " })
	if err != nil {
		t.Fatalf("ResolveIDSecret: %v", err)
	}
	if string(secret) != "configured-secret" {
		t.Fatalf("secret = %q, want configured-secret", secret)
	}
}

func TestEncodeDecodeIDRoundTrip(t *testing.T) {
	for _, id := range []int64{1, 2, 42, 9990, 1 << 40} {
		token := EncodeID(id)
		if token == "" || strings.ContainsAny(token, "0123456789") == false {
			// Tokens are base64url; they may contain digits by chance, but must
			// never equal the decimal identifier.
			if token == "42" {
				t.Errorf("token for %d looks like the raw identifier", id)
			}
		}
		decoded, err := DecodeID(token)
		if err != nil {
			t.Fatalf("DecodeID(%d): %v", id, err)
		}
		if decoded != id {
			t.Errorf("round trip %d -> %q -> %d", id, token, decoded)
		}
	}
}

func TestEncodeIDIsDeterministicAndOpaque(t *testing.T) {
	if EncodeID(7) != EncodeID(7) {
		t.Errorf("encoding is not deterministic")
	}
	if EncodeID(7) == EncodeID(8) {
		t.Errorf("different identifiers encode identically")
	}
	if EncodeID(7) == "7" {
		t.Errorf("identifier is not opaque")
	}
}

func TestDecodeIDRejectsTamperingAndGarbage(t *testing.T) {
	token := EncodeID(42)
	tampered := []byte(token)
	if tampered[0] == 'A' {
		tampered[0] = 'B'
	} else {
		tampered[0] = 'A'
	}
	for _, value := range []string{"", "42", "not-a-token", string(tampered)} {
		if _, err := DecodeID(value); !errors.Is(err, ErrInvalidID) {
			t.Errorf("DecodeID(%q) = %v, want ErrInvalidID", value, err)
		}
	}
}

func TestDecodeIDRejectsZero(t *testing.T) {
	if _, err := DecodeID(EncodeID(0)); !errors.Is(err, ErrInvalidID) {
		t.Errorf("DecodeID(0) = %v, want ErrInvalidID", err)
	}
}

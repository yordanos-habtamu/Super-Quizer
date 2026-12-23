package utils

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	secret := "my-super-secret-master-key"
	apiKey := "sk-live-abc1234567890"

	enc, err := Encrypt(apiKey, secret)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	if enc == apiKey {
		t.Fatalf("ciphertext must not equal plaintext")
	}

	dec, err := Decrypt(enc, secret)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if dec != apiKey {
		t.Fatalf("got %q, want %q", dec, apiKey)
	}

	if _, err := Decrypt(enc, "wrong-secret"); err == nil {
		t.Fatalf("expected error decrypting with wrong key")
	}
}

package crypto

import (
	"testing"
)

func testKey() string {
	return "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	enc, err := NewEncryptor(testKey())
	if err != nil {
		t.Fatal(err)
	}
	plain := "ssh-rsa AAAA... secret-key-content"
	cipher, err := enc.Encrypt(plain)
	if err != nil {
		t.Fatal(err)
	}
	if cipher == plain {
		t.Fatal("ciphertext should differ from plaintext")
	}
	got, err := enc.Decrypt(cipher)
	if err != nil {
		t.Fatal(err)
	}
	if got != plain {
		t.Fatalf("got %q want %q", got, plain)
	}
}

func TestEncryptEmpty(t *testing.T) {
	enc, _ := NewEncryptor(testKey())
	c, err := enc.Encrypt("")
	if err != nil || c != "" {
		t.Fatalf("empty encrypt: c=%q err=%v", c, err)
	}
	d, err := enc.Decrypt("")
	if err != nil || d != "" {
		t.Fatalf("empty decrypt: d=%q err=%v", d, err)
	}
}

func TestInvalidKey(t *testing.T) {
	_, err := NewEncryptor("tooshort")
	if err != ErrInvalidKey {
		t.Fatalf("got %v want ErrInvalidKey", err)
	}
}
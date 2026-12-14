package crypto

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func testKey(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestNewKeyring(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		wantErr bool
	}{
		{"valid 32 bytes", testKey(t, 32), false},
		{"empty", "", true},
		{"not base64", "!!!not-base64!!!", true},
		{"16 bytes", testKey(t, 16), true},
		{"33 bytes", testKey(t, 33), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewKeyring(tt.key)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), tt.key) && tt.key != "" {
				t.Fatal("error leaks the key")
			}
		})
	}
}

func TestRoundTripAndTamper(t *testing.T) {
	kr, err := NewKeyring(testKey(t, 32))
	if err != nil {
		t.Fatal(err)
	}
	secret, aad := []byte("sk-test-1234567890"), []byte("user|strong")

	ct, ver, err := kr.Encrypt(secret, aad)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ct, secret) {
		t.Fatal("ciphertext contains plaintext")
	}
	ct2, _, _ := kr.Encrypt(secret, aad)
	if bytes.Equal(ct, ct2) {
		t.Fatal("nonce reused: identical ciphertexts")
	}

	flipped := append([]byte(nil), ct...)
	flipped[len(flipped)-1] ^= 1
	nonceFlipped := append([]byte(nil), ct...)
	nonceFlipped[0] ^= 1

	tests := []struct {
		name    string
		ct      []byte
		aad     []byte
		version int
		wantErr bool
	}{
		{"round trip", ct, aad, ver, false},
		{"flipped tag bit", flipped, aad, ver, true},
		{"flipped nonce bit", nonceFlipped, aad, ver, true},
		{"truncated", ct[:10], aad, ver, true},
		{"empty", nil, aad, ver, true},
		{"wrong aad", ct, []byte("user|weak"), ver, true},
		{"unknown version", ct, aad, ver + 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := kr.Decrypt(tt.ct, tt.aad, tt.version)
			if tt.wantErr {
				if err != ErrDecrypt {
					t.Fatalf("err = %v, want ErrDecrypt", err)
				}
				return
			}
			if err != nil || !bytes.Equal(got, secret) {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}

	other, _ := NewKeyring(testKey(t, 32))
	if _, err := other.Decrypt(ct, aad, ver); err != ErrDecrypt {
		t.Fatalf("wrong master key: err = %v", err)
	}
}

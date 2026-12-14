// Package crypto seals secrets (user API keys) with AES-256-GCM.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const keySize = 32

// CurrentVersion is stored next to every ciphertext. To rotate the master key,
// add the new key to the Keyring under a new version and re-encrypt rows lazily.
const CurrentVersion = 1

var ErrDecrypt = errors.New("crypto: cannot decrypt")

// Keyring holds the master keys by version.
type Keyring struct {
	keys map[int]cipher.AEAD
}

// ParseKey decodes a base64 master key (`openssl rand -base64 32`) and checks its length.
func ParseKey(b64 string) ([]byte, error) {
	b64 = strings.TrimSpace(b64)
	if b64 == "" {
		return nil, errors.New("AI_MASTER_KEY is required (generate one with: openssl rand -base64 32)")
	}
	key, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, errors.New("AI_MASTER_KEY must be base64 (generate one with: openssl rand -base64 32)")
	}
	if len(key) != keySize {
		return nil, fmt.Errorf("AI_MASTER_KEY must decode to %d bytes, got %d", keySize, len(key))
	}
	return key, nil
}

// NewKeyring builds a keyring whose CurrentVersion key is the given base64 master key.
func NewKeyring(masterKeyB64 string) (*Keyring, error) {
	key, err := ParseKey(masterKeyB64)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Keyring{keys: map[int]cipher.AEAD{CurrentVersion: aead}}, nil
}

// Encrypt seals plaintext with the current key. aad binds the ciphertext to its
// row (e.g. user id + tier) so it cannot be moved to another one.
// The result is nonce || ciphertext || tag.
func (k *Keyring) Encrypt(plaintext, aad []byte) (ciphertext []byte, version int, err error) {
	aead := k.keys[CurrentVersion]
	nonce := make([]byte, aead.NonceSize(), aead.NonceSize()+len(plaintext)+aead.Overhead())
	if _, err := rand.Read(nonce); err != nil {
		return nil, 0, err
	}
	return aead.Seal(nonce, nonce, plaintext, aad), CurrentVersion, nil
}

// Decrypt opens a value produced by Encrypt with the same aad and version.
func (k *Keyring) Decrypt(ciphertext, aad []byte, version int) ([]byte, error) {
	aead, ok := k.keys[version]
	if !ok || len(ciphertext) < aead.NonceSize()+aead.Overhead() {
		return nil, ErrDecrypt
	}
	nonce, sealed := ciphertext[:aead.NonceSize()], ciphertext[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, sealed, aad)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plain, nil
}

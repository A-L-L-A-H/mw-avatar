package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"golang.org/x/crypto/pbkdf2"
)

// ErrDecryptionFailed is returned when decryption fails (wrong key, corrupted data, etc.)
var ErrDecryptionFailed = errors.New("decryption failed: invalid key or corrupted data")

// KeyLength is the AES-256 key length in bytes
const KeyLength = 32

// NonceLength is the GCM nonce length in bytes
const NonceLength = 12

// DeriveKey derives a 32-byte encryption key from a passphrase using PBKDF2-SHA256
func DeriveKey(passphrase string, salt []byte) []byte {
	return pbkdf2.Key([]byte(passphrase), salt, 100000, KeyLength, sha256.New)
}

// GenerateSalt generates a random salt for key derivation
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return salt, nil
}

// Encrypt encrypts plaintext using AES-256-GCM with a derived key
// Returns base64-encoded ciphertext with salt prepended: salt|ciphertext|tag
func Encrypt(passphrase string, plaintext []byte) (string, error) {
	if len(plaintext) == 0 {
		return "", nil
	}

	salt, err := GenerateSalt()
	if err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key := DeriveKey(passphrase, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("new gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// Combine salt + nonce + ciphertext
	result := make([]byte, len(salt)+len(nonce)+len(ciphertext))
	copy(result[0:], salt)
	copy(result[len(salt):], nonce)
	copy(result[len(salt)+len(nonce):], ciphertext)

	return base64.StdEncoding.EncodeToString(result), nil
}

// Decrypt decrypts base64-encoded ciphertext using AES-256-GCM with a derived key
func Decrypt(passphrase, encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, nil
	}

	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode base64: %w", err)
	}

	if len(data) < 16+NonceLength {
		return nil, ErrDecryptionFailed
	}

	salt := data[:16]
	nonce := data[16 : 16+NonceLength]
	ciphertext := data[16+NonceLength:]

	key := DeriveKey(passphrase, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("new cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("new gcm: %w", err)
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}

// MustEncrypt encrypts and panics on error (for initialization)
func MustEncrypt(passphrase string, plaintext []byte) string {
	result, err := Encrypt(passphrase, plaintext)
	if err != nil {
		panic(err)
	}
	return result
}

// MustDecrypt decrypts and panics on error (for initialization)
func MustDecrypt(passphrase, encoded string) []byte {
	result, err := Decrypt(passphrase, encoded)
	if err != nil {
		panic(err)
	}
	return result
}
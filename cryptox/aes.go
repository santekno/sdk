package cryptox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// AESKeyLen is the required key length for AES-256.
const AESKeyLen = 32

// ErrInvalidKey is returned when a key has an unsupported length.
var ErrInvalidKey = errors.New("cryptox: invalid key length")

// EncryptAESGCM encrypts plaintext using AES-256-GCM. Key MUST be exactly
// 32 bytes. The returned ciphertext has the nonce prepended (12 bytes nonce
// + ciphertext + 16-byte auth tag).
func EncryptAESGCM(key, plaintext []byte) ([]byte, error) {
	return EncryptAESGCMWithAAD(key, plaintext, nil)
}

// DecryptAESGCM decrypts a payload produced by EncryptAESGCM.
func DecryptAESGCM(key, ciphertext []byte) ([]byte, error) {
	return DecryptAESGCMWithAAD(key, ciphertext, nil)
}

// EncryptAESGCMWithAAD encrypts plaintext using AES-256-GCM and binds the
// ciphertext to aad (additional authenticated data, for example a row id plus
// a purpose string). The aad is authenticated but not encrypted and is not
// stored in the output; the caller must supply the same aad to decrypt. The
// output format is identical to EncryptAESGCM. A nil aad and an empty aad are
// equivalent (EncryptAESGCM is this function with nil aad).
func EncryptAESGCMWithAAD(key, plaintext, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, aad), nil
}

// DecryptAESGCMWithAAD decrypts a payload produced by EncryptAESGCMWithAAD.
// It fails if aad differs from the value used at encryption time.
func DecryptAESGCMWithAAD(key, ciphertext, aad []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("cryptox: ciphertext too short")
	}
	nonce, body := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	return gcm.Open(nil, nonce, body, aad)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != AESKeyLen {
		return nil, fmt.Errorf("%w: AES-256-GCM requires a %d-byte key", ErrInvalidKey, AESKeyLen)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// GenerateAESKey returns a fresh random 32-byte key suitable for AES-256.
func GenerateAESKey() ([]byte, error) {
	k := make([]byte, AESKeyLen)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	return k, nil
}

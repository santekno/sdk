package cryptox_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/santekno/sdk/cryptox"
)

func TestAESGCMWithAAD(t *testing.T) {
	key, _ := cryptox.GenerateAESKey()
	other, _ := cryptox.GenerateAESKey()
	pt := []byte("refresh-token")
	aad := []byte("row-1|yt-refresh")

	ct, err := cryptox.EncryptAESGCMWithAAD(key, pt, aad)
	if err != nil {
		t.Fatal(err)
	}
	if len(ct) != 12+len(pt)+16 {
		t.Fatalf("unexpected length %d", len(ct))
	}
	tampered := append([]byte(nil), ct...)
	tampered[len(tampered)-1] ^= 1
	short := ct[:5]

	tests := []struct {
		name string
		key  []byte
		ct   []byte
		aad  []byte
		ok   bool
	}{
		{"roundtrip", key, ct, aad, true},
		{"wrong aad", key, ct, []byte("row-1|other"), false},
		{"aad swap between rows", key, ct, []byte("row-2|yt-refresh"), false},
		{"missing aad", key, ct, nil, false},
		{"wrong key", other, ct, aad, false},
		{"tampered tag", key, tampered, aad, false},
		{"short ciphertext", key, short, aad, false},
		{"bad key length", key[:16], ct, aad, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cryptox.DecryptAESGCMWithAAD(tt.key, tt.ct, tt.aad)
			if tt.ok {
				if err != nil || !bytes.Equal(got, pt) {
					t.Fatalf("got %q, %v", got, err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestAESGCMWithAAD_NilEqualsEmptyAndLegacy(t *testing.T) {
	key, _ := cryptox.GenerateAESKey()
	ct, _ := cryptox.EncryptAESGCMWithAAD(key, []byte("x"), nil)
	if _, err := cryptox.DecryptAESGCMWithAAD(key, ct, []byte{}); err != nil {
		t.Fatalf("nil vs empty: %v", err)
	}
	if _, err := cryptox.DecryptAESGCM(key, ct); err != nil {
		t.Fatalf("legacy decrypt: %v", err)
	}
	legacy, _ := cryptox.EncryptAESGCM(key, []byte("x"))
	if _, err := cryptox.DecryptAESGCMWithAAD(key, legacy, nil); err != nil {
		t.Fatalf("legacy encrypt: %v", err)
	}
}

func TestAESGCMWithAAD_InvalidKey(t *testing.T) {
	_, err := cryptox.EncryptAESGCMWithAAD([]byte("short"), []byte("x"), nil)
	if !errors.Is(err, cryptox.ErrInvalidKey) {
		t.Fatalf("got %v", err)
	}
}

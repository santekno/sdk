package cryptox_test

import (
	"fmt"

	"github.com/santekno/sdk/cryptox"
)

func ExampleEncryptAESGCM() {
	key, _ := cryptox.GenerateAESKey()
	plaintext := []byte("hello, AES-GCM!")

	ciphertext, err := cryptox.EncryptAESGCM(key, plaintext)
	if err != nil {
		panic(err)
	}

	decrypted, err := cryptox.DecryptAESGCM(key, ciphertext)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(decrypted))
	// Output: hello, AES-GCM!
}

func ExampleGenerateAESKey() {
	key, err := cryptox.GenerateAESKey()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(key))
	// Output: 32
}

func ExampleEncryptAESGCMWithAAD() {
	key, _ := cryptox.GenerateAESKey()
	aad := []byte("row-42|refresh-token")
	ct, _ := cryptox.EncryptAESGCMWithAAD(key, []byte("secret"), aad)
	pt, _ := cryptox.DecryptAESGCMWithAAD(key, ct, aad)
	_, err := cryptox.DecryptAESGCMWithAAD(key, ct, []byte("row-43|refresh-token"))
	fmt.Println(string(pt), err != nil)
	// Output: secret true
}

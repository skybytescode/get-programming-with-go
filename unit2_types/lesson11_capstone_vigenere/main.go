package main

import (
	"fmt"
	"strings"
)

func encrypt(plaintext, key string) string {
	key = strings.ToUpper(key)
	plain := strings.ToUpper(plaintext)
	var result strings.Builder
	keyIdx := 0
	for _, ch := range plain {
		if ch < 'A' || ch > 'Z' {
			result.WriteRune(ch)
			continue
		}
		shift := rune(key[keyIdx%len(key)] - 'A')
		encrypted := (ch-'A'+shift)%26 + 'A'
		result.WriteRune(encrypted)
		keyIdx++
	}
	return result.String()
}

func decrypt(ciphertext, key string) string {
	key = strings.ToUpper(key)
	var result strings.Builder
	keyIdx := 0
	for _, ch := range ciphertext {
		if ch < 'A' || ch > 'Z' {
			result.WriteRune(ch)
			continue
		}
		shift := rune(key[keyIdx%len(key)] - 'A')
		decrypted := (ch-'A'-shift+26)%26 + 'A'
		result.WriteRune(decrypted)
		keyIdx++
	}
	return result.String()
}

func main() {
	message := "Attack at dawn"
	key := "GOLANG"

	encrypted := encrypt(message, key)
	decrypted := decrypt(encrypted, key)

	fmt.Println("Plaintext: ", message)
	fmt.Println("Key:       ", key)
	fmt.Println("Encrypted: ", encrypted)
	fmt.Println("Decrypted: ", decrypted)
	fmt.Println("Match:     ", strings.ToUpper(strings.ReplaceAll(message, " ", " ")) == strings.ReplaceAll(decrypted, " ", " "))

	// Another example
	msg2 := "The quick brown fox"
	key2 := "SECRET"
	enc2 := encrypt(msg2, key2)
	dec2 := decrypt(enc2, key2)
	fmt.Printf("\n%q + %q -> %q -> %q\n", msg2, key2, enc2, dec2)
}

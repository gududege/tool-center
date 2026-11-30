// Package secret obfuscates local secrets written to settings.json.
//
// This is obfuscation, not secure storage: the key is fixed inside the binary, so anyone with the
// file and the application can recover the value. It only keeps a stored credential from being
// readable at a glance when the settings file is opened, copied or pasted into an issue. Values
// without the "enc:v1:" prefix are treated as plain text so settings written by older versions
// still load.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

const encodingPrefix = "enc:v1:"

// key is derived from a fixed application string: it is deliberately recoverable, see the package
// comment.
var key = sha256.Sum256([]byte("tool-center/settings/credential-obfuscation/v1"))

// Seal obfuscates a secret. Empty values and already-sealed values are returned unchanged, so
// sealing twice is harmless.
func Seal(value string) string {
	if value == "" || strings.HasPrefix(value, encodingPrefix) {
		return value
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return value
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return value
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return value
	}
	sealed := gcm.Seal(nonce, nonce, []byte(value), nil)
	return encodingPrefix + base64.StdEncoding.EncodeToString(sealed)
}

// Open reverses Seal. A value without the prefix is returned as-is; a corrupted value becomes an
// empty secret instead of surfacing ciphertext in the UI.
func Open(value string) string {
	if !strings.HasPrefix(value, encodingPrefix) {
		return value
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, encodingPrefix))
	if err != nil {
		return ""
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return ""
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil || len(raw) < gcm.NonceSize() {
		return ""
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return ""
	}
	return string(plain)
}

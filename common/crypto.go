package common

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const ChannelKeyCipherPrefix = "enc:v1:"

func resolveChannelKeyMasterSecret() string {
	if secret := strings.TrimSpace(os.Getenv("CHANNEL_KEY_SECRET")); secret != "" {
		return secret
	}
	return strings.TrimSpace(os.Getenv("CRYPTO_SECRET"))
}

// IsChannelKeyEncryptionConfigured reports whether a persistent master secret
// is configured for encrypting upstream channel credentials at rest.
func IsChannelKeyEncryptionConfigured() bool {
	return resolveChannelKeyMasterSecret() != ""
}

func deriveChannelAESKey(secret string) []byte {
	sum := sha256.Sum256([]byte("new-api:channel-key:v1:" + secret))
	return sum[:]
}

// EncryptChannelKey encrypts plaintext upstream credentials using AES-256-GCM
// when a persistent master key is configured. Already-encrypted or empty values
// are returned unchanged.
func EncryptChannelKey(plain string) (string, error) {
	if plain == "" || strings.HasPrefix(plain, ChannelKeyCipherPrefix) {
		return plain, nil
	}
	secret := resolveChannelKeyMasterSecret()
	if secret == "" {
		return plain, nil
	}
	block, err := aes.NewCipher(deriveChannelAESKey(secret))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return ChannelKeyCipherPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptChannelKey decrypts an AES-256-GCM encrypted channel key. Plaintext
// legacy values without the enc:v1: prefix are returned as-is for smooth upgrade.
func DecryptChannelKey(stored string) (string, error) {
	trimmed, ok := strings.CutPrefix(stored, ChannelKeyCipherPrefix)
	if !ok {
		return stored, nil
	}
	secret := resolveChannelKeyMasterSecret()
	if secret == "" {
		return "", errors.New("encrypted channel key requires CHANNEL_KEY_SECRET or CRYPTO_SECRET")
	}
	raw, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(deriveChannelAESKey(secret))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("encrypted channel key payload is too short")
	}
	plain, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func GenerateHMACWithKey(key []byte, data string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func GenerateHMAC(data string) string {
	h := hmac.New(sha256.New, []byte(CryptoSecret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func Password2Hash(password string) (string, error) {
	passwordBytes := []byte(password)
	hashedPassword, err := bcrypt.GenerateFromPassword(passwordBytes, bcrypt.DefaultCost)
	return string(hashedPassword), err
}

func ValidatePasswordAndHash(password string, hash string) bool {
	if strings.HasPrefix(hash, "$argon2id$") {
		return validateArgon2AccountPassword(password, hash)
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

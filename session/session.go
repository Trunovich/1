package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
)

var secretKey = getSecretKey()

func getSecretKey() []byte {
	if envSecret := os.Getenv("SESSION_SECRET"); envSecret != "" {
		return []byte(envSecret)
	}
	// Запасной ключ для локального запуска
	return []byte("dev-fishing-club-secret-key-change-in-prod")
}

func Sign(payload string) string {
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return payload + "." + sig
}

// Verify проверяет подпись куки и возвращает исходный payload ("id:role")
func Verify(cookieVal string) (string, bool) {
	dotIdx := strings.LastIndex(cookieVal, ".")
	if dotIdx <= 0 {
		return "", false
	}

	payload := cookieVal[:dotIdx]
	sigHex := cookieVal[dotIdx+1:]

	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		return "", false
	}

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(payload))
	expectedMAC := mac.Sum(nil)

	if !hmac.Equal(sigBytes, expectedMAC) {
		return "", false
	}

	return payload, true
}

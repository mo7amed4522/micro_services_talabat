package utils

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"

	"github.com/google/uuid"
)

func UUID() string {
	return uuid.NewString()
}

func RandomHex(length int) (string, error) {
	if length < 1 {
		length = 1
	}
	raw := make([]byte, length)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func NormalizeName(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

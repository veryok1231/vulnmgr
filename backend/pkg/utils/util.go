package utils

import (
	"crypto/rand"
	"encoding/hex"
	"os"
)

func RandHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "000000"
	}
	return hex.EncodeToString(b)
}

func MkdirAll(p string) error {
	return os.MkdirAll(p, 0o755)
}

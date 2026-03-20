package infra

import (
	"crypto/rand"
	"encoding/hex"
)

func RandomHexString(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}

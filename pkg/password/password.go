package password

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

var ErrWeak = errors.New("weak password")

func Hash(secret, value string) (string, error) {
	if len(value) < 8 {
		return "", ErrWeak
	}
	sum := sha256.Sum256([]byte(secret + "\x00" + value))
	return hex.EncodeToString(sum[:]), nil
}
func Verify(secret, value, encoded string) bool {
	got, _ := Hash(secret, value)
	return strings.EqualFold(got, encoded)
}

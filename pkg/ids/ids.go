package ids

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func New(prefix string) (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b)), nil
}
func Must(prefix string) string {
	id, err := New(prefix)
	if err != nil {
		panic(err)
	}
	return id
}
func Valid(value, prefix string) bool {
	if len(value) != len(prefix)+25 {
		return false
	}
	if value[:len(prefix)+1] != prefix+"_" {
		return false
	}
	_, err := hex.DecodeString(value[len(prefix)+1:])
	return err == nil
}

package archive

import (
	"crypto/sha256"
	"encoding/hex"
)

// Digest returns the hex sha256 of body.
func Digest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
